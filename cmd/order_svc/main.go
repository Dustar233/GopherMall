package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"strconv"

	"gophermall/pb" // 引入我们刚才生成的 protobuf 包

	amqp "github.com/rabbitmq/amqp091-go"
	"google.golang.org/grpc"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// ======= 基础设施配置 =======
var (
	db        *gorm.DB
	mqConn    *amqp.Connection
	mqChannel *amqp.Channel
)

type OrderMessage struct {
	UserID    string `json:"user_id"`
	ProductID string `json:"product_id"`
}

type OrderInfo struct {
	ID        int64 `gorm:"primaryKey"`
	UserID    int64
	ProductID int64
	Status    int
}

func (OrderInfo) TableName() string { return "order_info" }

func initDB() {
	dsn := "root:root@tcp(127.0.0.1:3306)/gophermall?charset=utf8mb4&parseTime=True&loc=Local"
	var err error
	db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("MySQL 连接失败: %v", err)
	}
	// 重置数据以便测试
	db.Exec("UPDATE product SET stock = 10000 WHERE id = 1")
	db.Exec("TRUNCATE TABLE order_info")
	fmt.Println("👉 OrderService: MySQL 初始化完成")
}

func initMQ() {
	var err error
	mqConn, err = amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatalf("RabbitMQ 连接失败: %v", err)
	}
	mqChannel, err = mqConn.Channel()
	mqChannel.QueueDeclare("seckill_order_queue", true, false, false, false, nil)
	fmt.Println("👉 OrderService: RabbitMQ 消费者已连接")
}

// ======= 核心业务 1：MQ 消费者落盘 =======
func startConsumer() {
	msgs, _ := mqChannel.Consume("seckill_order_queue", "", true, false, false, false, nil)
	go func() {
		for d := range msgs {
			var msg OrderMessage
			json.Unmarshal(d.Body, &msg)
			uID, _ := strconv.ParseInt(msg.UserID, 10, 64)
			pID, _ := strconv.ParseInt(msg.ProductID, 10, 64)

			db.Transaction(func(tx *gorm.DB) error {
				res := tx.Exec("UPDATE product SET stock = stock - 1 WHERE id = ? AND stock > 0", pID)
				if res.RowsAffected == 0 {
					return fmt.Errorf("库存不足")
				}
				order := OrderInfo{UserID: uID, ProductID: pID, Status: 1}
				return tx.Create(&order).Error
			})
			fmt.Printf("[后台消费] 用户 %d 的订单已写入 MySQL！\n", uID)
		}
	}()
}

// ======= 核心业务 2：gRPC 服务端实现 =======
// 必须嵌入 pb.UnimplementedOrderServiceServer
type orderServer struct {
	pb.UnimplementedOrderServiceServer
}

// 实现 proto 文件中定义的 GetOrderStatus 方法
func (s *orderServer) GetOrderStatus(ctx context.Context, req *pb.OrderStatusRequest) (*pb.OrderStatusResponse, error) {
	var order OrderInfo
	// 去数据库里查一查，有没有这条订单记录
	result := db.Where("user_id = ? AND product_id = ?", req.UserId, req.ProductId).First(&order)

	if result.RowsAffected == 0 {
		// 还没查到，说明 MQ 还没消费到，或者排队失败了
		return &pb.OrderStatusResponse{Status: 0, Message: "仍在排队中或抢购失败"}, nil
	}
	// 查到了！
	return &pb.OrderStatusResponse{Status: 1, Message: "抢购成功，订单已物理生成！"}, nil
}

func main() {
	initDB()
	initMQ()
	defer mqConn.Close()
	defer mqChannel.Close()

	// 1. 启动异步消费者
	startConsumer()

	// 2. 启动 gRPC 服务监听内部端口 50051
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("gRPC 端口监听失败: %v", err)
	}

	grpcServer := grpc.NewServer()
	// 将我们的具体实现注册到 gRPC 框架中
	pb.RegisterOrderServiceServer(grpcServer, &orderServer{})

	fmt.Println("🚀 Order 微服务已启动，正在监听 gRPC 端口 50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("gRPC 服务启动失败: %v", err)
	}
}
