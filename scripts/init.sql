-- 创建数据库
CREATE DATABASE IF NOT EXISTS `gophermall` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE `gophermall`;

-- 创建商品表
CREATE TABLE IF NOT EXISTS `product` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(100) NOT NULL COMMENT '商品名称',
  `price` DECIMAL(10,2) NOT NULL COMMENT '价格',
  `stock` INT NOT NULL COMMENT '真实库存',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 创建订单表
CREATE TABLE IF NOT EXISTS `order_info` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT NOT NULL COMMENT '用户ID',
  `product_id` BIGINT NOT NULL COMMENT '商品ID',
  `status` TINYINT NOT NULL DEFAULT 0 COMMENT '0:创建中 1:已付款',
  `create_time` TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  -- 重点：防止同一个用户买同一个商品两次的最后一道防线
  UNIQUE KEY `idx_user_product` (`user_id`, `product_id`) 
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 插入一条测试数据（1台 iPhone 15 Pro，库存 100 台）
INSERT INTO `product` (`name`, `price`, `stock`) VALUES ('iPhone 15 Pro', 7999.00, 100);