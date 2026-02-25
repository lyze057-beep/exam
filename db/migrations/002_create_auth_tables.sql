-- 用户表
CREATE TABLE users (
  id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '用户ID',
  phone_number VARCHAR(20) UNIQUE NOT NULL COMMENT '手机号',
  password VARCHAR(128) NOT NULL COMMENT '密码哈希',
  nick_name VARCHAR(100) COMMENT '昵称',
  avatar VARCHAR(500) COMMENT '头像URL',
  user_type ENUM('passenger', 'driver', 'admin') DEFAULT 'passenger' COMMENT '用户类型',
  status ENUM('active', 'frozen', 'banned') DEFAULT 'active' COMMENT '账户状态',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  last_login_at TIMESTAMP NULL COMMENT '最后登录时间',
  
  KEY idx_phone (phone_number),
  KEY idx_status (status),
  KEY idx_user_type (user_type),
  KEY idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

-- 短信验证码表
CREATE TABLE sms_verify_codes (
  id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '验证码记录ID',
  phone_number VARCHAR(20) NOT NULL COMMENT '手机号',
  code VARCHAR(10) NOT NULL COMMENT '验证码',
  purpose ENUM('register', 'login', 'reset_password', 'bind_phone') DEFAULT 'register' COMMENT '验证码用途',
  attempts INT DEFAULT 0 COMMENT '验证尝试次数',
  max_attempts INT DEFAULT 5 COMMENT '最大尝试次数',
  is_used BOOLEAN DEFAULT FALSE COMMENT '是否已使用',
  used_at TIMESTAMP NULL COMMENT '使用时间',
  expires_at TIMESTAMP NOT NULL COMMENT '过期时间',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  
  KEY idx_phone_purpose (phone_number, purpose),
  KEY idx_created_at (created_at),
  KEY idx_expires_at (expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='短信验证码表';

-- 会话表
CREATE TABLE sessions (
  id VARCHAR(100) PRIMARY KEY COMMENT '会话ID',
  user_id BIGINT NOT NULL COMMENT '用户ID',
  token VARCHAR(128) UNIQUE NOT NULL COMMENT '认证令牌',
  expires_at TIMESTAMP NOT NULL COMMENT '过期时间',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  last_used_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '最后使用时间',
  
  KEY idx_user_id (user_id),
  KEY idx_token (token),
  KEY idx_expires_at (expires_at),
  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户会话表';

-- 登录日志表（用于审计和安全分析）
CREATE TABLE login_logs (
  id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '日志ID',
  user_id BIGINT NOT NULL COMMENT '用户ID',
  phone_number VARCHAR(20) NOT NULL COMMENT '手机号',
  login_method ENUM('password', 'sms_code') DEFAULT 'password' COMMENT '登录方式',
  ip_address VARCHAR(50) COMMENT '登录IP',
  device_info VARCHAR(500) COMMENT '设备信息',
  login_status ENUM('success', 'failed') DEFAULT 'success' COMMENT '登录状态',
  failure_reason VARCHAR(200) COMMENT '失败原因',
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '登录时间',
  
  KEY idx_user_id (user_id),
  KEY idx_phone_number (phone_number),
  KEY idx_created_at (created_at),
  FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='登录日志表';

-- 添加索引以加快查询
CREATE INDEX idx_sms_phone_purpose ON sms_verify_codes(phone_number, purpose, created_at DESC);
CREATE INDEX idx_sessions_user_created ON sessions(user_id, created_at DESC);
