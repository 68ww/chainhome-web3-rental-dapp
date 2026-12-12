/*
 Navicat Premium Dump SQL

 Source Server         : 本地连接
 Source Server Type    : MySQL
 Source Server Version : 80036 (8.0.36)
 Source Host           : localhost:3306
 Source Schema         : chainhome

 Target Server Type    : MySQL
 Target Server Version : 80036 (8.0.36)
 File Encoding         : 65001

 Date: 12/04/2026 02:04:37
*/

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for leases
-- ----------------------------
DROP TABLE IF EXISTS `leases`;
CREATE TABLE `leases`  (
  `id` int UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '合约ID，自增主键',
  `application_id` int UNSIGNED NOT NULL COMMENT '租赁申请ID，关联rental_applications表',
  `property_id` int UNSIGNED NOT NULL COMMENT '房源ID，关联properties表',
  `tenant_id` int NOT NULL COMMENT '租客ID，关联users表',
  `rent_amount` decimal(18, 2) NOT NULL COMMENT '租金金额',
  `deposit_amount` decimal(18, 2) NOT NULL COMMENT '押金金额',
  `lease_term` int NOT NULL COMMENT '租赁期限（月）',
  `start_date` date NOT NULL COMMENT '开始日期',
  `end_date` date NOT NULL COMMENT '结束日期',
  `status` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT 'pending' COMMENT '合约状态（pending=待支付，active=已激活，expired=已过期，terminated=已终止）',
  `transaction_hash` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '区块链交易哈希',
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_application_id`(`application_id` ASC) USING BTREE,
  INDEX `idx_property_id`(`property_id` ASC) USING BTREE,
  INDEX `idx_tenant_id`(`tenant_id` ASC) USING BTREE,
  INDEX `idx_status`(`status` ASC) USING BTREE,
  INDEX `idx_transaction_hash`(`transaction_hash` ASC) USING BTREE,
  CONSTRAINT `fk_lease_application` FOREIGN KEY (`application_id`) REFERENCES `rental_applications` (`id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `fk_lease_property` FOREIGN KEY (`property_id`) REFERENCES `properties` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Table structure for payments
-- ----------------------------
DROP TABLE IF EXISTS `payments`;
CREATE TABLE `payments`  (
  `id` int UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '支付ID，自增主键',
  `application_id` int UNSIGNED NOT NULL COMMENT '租赁申请ID，关联rental_applications表',
  `property_id` int UNSIGNED NOT NULL COMMENT '房源ID，关联properties表',
  `tenant_id` int NOT NULL COMMENT '租客ID，关联users表',
  `landlord_id` int NOT NULL COMMENT '房东ID，关联users表',
  `amount` decimal(18, 2) NOT NULL COMMENT '支付金额',
  `rent_amount` decimal(18, 2) NOT NULL COMMENT '租金金额',
  `deposit_amount` decimal(18, 2) NOT NULL COMMENT '押金金额',
  `transaction_hash` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '区块链交易哈希',
  `status` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT 'pending' COMMENT '支付状态（pending=待支付，completed=已完成，failed=失败）',
  `payment_method` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '支付方式',
  `from_address` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '支付方地址',
  `to_address` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '接收方地址',
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_application_id`(`application_id` ASC) USING BTREE,
  INDEX `idx_property_id`(`property_id` ASC) USING BTREE,
  INDEX `idx_tenant_id`(`tenant_id` ASC) USING BTREE,
  INDEX `idx_status`(`status` ASC) USING BTREE,
  INDEX `idx_transaction_hash`(`transaction_hash` ASC) USING BTREE,
  CONSTRAINT `fk_payment_application` FOREIGN KEY (`application_id`) REFERENCES `rental_applications` (`id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `fk_payment_property` FOREIGN KEY (`property_id`) REFERENCES `properties` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Table structure for properties
-- ----------------------------
DROP TABLE IF EXISTS `properties`;
CREATE TABLE `properties`  (
  `id` int UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '房源ID，自增主键',
  `landlord_id` int UNSIGNED NOT NULL COMMENT '房东ID，关联用户表',
  `blockchain_address` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '房东的区块链账户地址',
  `title` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '房源标题',
  `area` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '所在区域（市中心、郊区、商圈等）',
  `address` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '详细地址',
  `description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '详细描述',
  `house_type` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '户型（如1室0厅、2室1厅等）',
  `area_size` decimal(10, 2) NOT NULL COMMENT '建筑面积（平方米）',
  `direction` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '朝向（如朝南、朝北等）',
  `decoration` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '装修情况（毛坯、简装、中装、精装）',
  `rent` decimal(10, 2) NOT NULL COMMENT '租金（元/月）',
  `deposit` decimal(10, 2) NOT NULL COMMENT '押金（元）',
  `air_conditioner` tinyint(1) NULL DEFAULT 0 COMMENT '是否有空调（1=有，0=无）',
  `refrigerator` tinyint(1) NULL DEFAULT 0 COMMENT '是否有冰箱（1=有，0=无）',
  `washer` tinyint(1) NULL DEFAULT 0 COMMENT '是否有洗衣机（1=有，0=无）',
  `tv` tinyint(1) NULL DEFAULT 0 COMMENT '是否有电视（1=有，0=无）',
  `wifi` tinyint(1) NULL DEFAULT 0 COMMENT '是否有网络（1=有，0=无）',
  `parking` tinyint(1) NULL DEFAULT 0 COMMENT '是否有停车位（1=有，0=无）',
  `gas` tinyint(1) NULL DEFAULT 0 COMMENT '是否有天然气（1=有，0=无）',
  `water_heater` tinyint(1) NULL DEFAULT 0 COMMENT '是否有热水器（1=有，0=无）',
  `images` mediumtext CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '房源图片URL，多个图片用逗号分隔',
  `data_hash` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '房源核心信息的哈希值，用于验证数据完整性',
  `transaction_hash` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '区块链交易哈希，用于在区块链上查询交易记录',
  `status` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT 'pending' COMMENT '房源状态（pending=待审核，published=已发布，rented=已出租，offline=已下架）',
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_landlord_id`(`landlord_id` ASC) USING BTREE,
  INDEX `idx_status`(`status` ASC) USING BTREE,
  INDEX `idx_area`(`area` ASC) USING BTREE,
  INDEX `idx_blockchain_address`(`blockchain_address` ASC) USING BTREE,
  INDEX `idx_data_hash`(`data_hash` ASC) USING BTREE,
  INDEX `idx_transaction_hash`(`transaction_hash` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Table structure for rental_applications
-- ----------------------------
DROP TABLE IF EXISTS `rental_applications`;
CREATE TABLE `rental_applications`  (
  `id` int UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '申请ID，自增主键',
  `property_id` int UNSIGNED NOT NULL COMMENT '房源ID，关联properties表',
  `tenant_id` int NOT NULL COMMENT '租客ID，关联users表',
  `lease_term` int NOT NULL COMMENT '租赁期限（月）',
  `move_in_date` date NOT NULL COMMENT '入住时间',
  `notes` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL COMMENT '特殊需求或备注',
  `status` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT 'pending' COMMENT '申请状态（pending=待审核，approved=已通过，rejected=已拒绝）',
  `data_hash` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL COMMENT '申请数据的哈希值，用于验证数据完整性',
  `transaction_hash` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NULL DEFAULT NULL COMMENT '区块链交易哈希，用于在区块链上查询交易记录',
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `idx_property_id`(`property_id` ASC) USING BTREE,
  INDEX `idx_tenant_id`(`tenant_id` ASC) USING BTREE,
  INDEX `idx_status`(`status` ASC) USING BTREE,
  INDEX `idx_data_hash`(`data_hash` ASC) USING BTREE,
  INDEX `idx_transaction_hash`(`transaction_hash` ASC) USING BTREE,
  CONSTRAINT `fk_rental_application_property` FOREIGN KEY (`property_id`) REFERENCES `properties` (`id`) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT `fk_rental_application_tenant` FOREIGN KEY (`tenant_id`) REFERENCES `users` (`id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_unicode_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Table structure for users
-- ----------------------------
DROP TABLE IF EXISTS `users`;
CREATE TABLE `users`  (
  `id` int NOT NULL AUTO_INCREMENT,
  `username` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `phone` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `password` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `role` enum('admin','landlord','tenant') CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `security_question` enum('1','2','3','4') CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `security_answer` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `username`(`username` ASC) USING BTREE,
  UNIQUE INDEX `phone`(`phone` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 11 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = Dynamic;

SET FOREIGN_KEY_CHECKS = 1;
