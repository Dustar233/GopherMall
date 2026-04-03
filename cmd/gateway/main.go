package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"strconv"

	"gophermall/pb" // 引入 protobuf

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	rdb         *redis.Client
	mqConn      *amqp.Connection
	mqChannel   *amqp.Channel
	orderClient pb.OrderServiceClient // gRPC 客户端
	ctx         = context.Background()
)

const seckillLuaScript = `
if (redis.call('sismember', KEYS[2], ARGV[1]) == 1) then return 2 end
local stock = tonumber(redis.call('get', KEYS[1]))
if (stock == nil or stock <= 0) then return 1 end
redis.call('decr', KEYS[1])
redis.call('sadd', KEYS[2], ARGV[1])
return 0
`

func initRedis() {
	rdb = redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	rdb.Set(ctx, "seckill:stock:1", 10000, 0)
	rdb.Del(ctx, "seckill:users:1")
	fmt.Println("👉 Gateway: Redis 已连接，内存库存重置为 10")
}

func initMQ() {
	var err error
	mqConn, err = amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatalf("RabbitMQ 连接失败: %v", err)
	}
	mqChannel, err = mqConn.Channel()
	fmt.Println("👉 Gateway: RabbitMQ 生产者已连接")
}

func initGRPCClient() {
	// 拨号连接到 Order 微服务暴露的 50051 端口 (禁用安全加密传输)
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("无法连接到订单服务: %v", err)
	}
	// 实例化订单服务的客户端句柄
	orderClient = pb.NewOrderServiceClient(conn)
	fmt.Println("👉 Gateway: 已建立与 Order 微服务的 gRPC 通道")
}

type OrderMessage struct {
	UserID    string `json:"user_id"`
	ProductID string `json:"product_id"`
}

func main() {
	initRedis()
	initMQ()
	initGRPCClient()
	defer mqConn.Close()
	defer mqChannel.Close()

	r := gin.Default()

	// 1. 允许跨域请求 (为了让前端能调通)
	r.Use(cors.Default())

	// 2. 查询当前实时库存 (供前端展示)
	r.GET("/product/stock", func(c *gin.Context) {
		productID := c.Query("product_id")
		// 从 Redis 读取实时库存 (最准、最快)
		stock, _ := rdb.Get(ctx, "seckill:stock:"+productID).Int()
		c.JSON(200, gin.H{"product_id": productID, "stock": stock})
	})

	// 3. 管理员接口：增加/重置库存
	r.POST("/admin/stock", func(c *gin.Context) {
		productID := c.Query("product_id")
		newStock := c.Query("stock")

		// A. 更新 Redis 库存
		rdb.Set(ctx, "seckill:stock:"+productID, newStock, 0)
		// B. 清空已抢购用户名单，允许重新抢购
		rdb.Del(ctx, "seckill:users:"+productID)

		c.JSON(200, gin.H{"msg": "库存重置成功，活动重新开始！"})
	})

	// 接口 1: 秒杀抢购
	r.POST("/seckill", func(c *gin.Context) {
		userID := c.Query("user_id")
		productID := c.Query("product_id")

		if userID == "test" {
			userID = strconv.Itoa(rand.Intn(1000000))
		}

		res, _ := rdb.Eval(ctx, seckillLuaScript, []string{"seckill:stock:" + productID, "seckill:users:" + productID}, userID).Result()

		switch res.(int64) {
		case 0:
			msg := OrderMessage{UserID: userID, ProductID: productID}
			body, _ := json.Marshal(msg)
			// 发送消息到 MQ
			mqChannel.PublishWithContext(ctx, "", "seckill_order_queue", false, false, amqp.Publishing{
				ContentType: "application/json",
				Body:        body,
			})
			c.JSON(200, gin.H{"code": 200, "msg": "抢购成功，排队中..."})
		case 1:
			c.JSON(200, gin.H{"code": 400, "msg": "手慢了，已被抢空"})
		case 2:
			c.JSON(200, gin.H{"code": 400, "msg": "请勿重复抢购"})
		}
	})

	// 接口 2: 轮询查询订单结果 (通过 gRPC 调用内部微服务)
	r.GET("/seckill/result", func(c *gin.Context) {
		userIDStr := c.Query("user_id")
		productIDStr := c.Query("product_id")
		uID, _ := strconv.ParseInt(userIDStr, 10, 64)
		pID, _ := strconv.ParseInt(productIDStr, 10, 64)

		// ✨ 核心：发起 RPC 远程调用，就像调用本地函数一样简单！
		resp, err := orderClient.GetOrderStatus(ctx, &pb.OrderStatusRequest{
			UserId:    uID,
			ProductId: pID,
		})

		if err != nil {
			c.JSON(500, gin.H{"error": "内部 RPC 调用失败"})
			return
		}

		// 将 gRPC 服务端的返回结果透传给前端
		c.JSON(200, gin.H{
			"status":  resp.Status,
			"message": resp.Message,
		})
	})

	fmt.Println("🚀 API Gateway 已启动: http://localhost:8080")
	r.Run(":8080")
}
