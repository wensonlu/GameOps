CREATE DATABASE IF NOT EXISTS game_ops DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
USE game_ops;

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

DROP TABLE IF EXISTS game_welfare_item;
DROP TABLE IF EXISTS game_welfare_fail;
DROP TABLE IF EXISTS game_welfare_task;
DROP TABLE IF EXISTS game_channel;
DROP TABLE IF EXISTS game_server;
DROP TABLE IF EXISTS game_announcement;
DROP TABLE IF EXISTS game_mail_item;
DROP TABLE IF EXISTS game_mail;
DROP TABLE IF EXISTS refund_order;
DROP TABLE IF EXISTS recharge_order;
DROP TABLE IF EXISTS player_gm_log;
DROP TABLE IF EXISTS player_asset_snapshot;
DROP TABLE IF EXISTS player_role;
DROP TABLE IF EXISTS player_account;
DROP TABLE IF EXISTS sys_operation_log;
DROP TABLE IF EXISTS sys_login_log;
DROP TABLE IF EXISTS sys_role_menu;
DROP TABLE IF EXISTS sys_menu;
DROP TABLE IF EXISTS sys_admin_role;
DROP TABLE IF EXISTS sys_role;
DROP TABLE IF EXISTS sys_admin;

CREATE TABLE sys_admin (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  username VARCHAR(64) NOT NULL COMMENT '登录账号',
  password VARCHAR(255) NOT NULL COMMENT '密码hash，初始化可为明文，首次登录后建议重置',
  nickname VARCHAR(64) NOT NULL DEFAULT '' COMMENT '昵称',
  mobile VARCHAR(32) NOT NULL DEFAULT '' COMMENT '手机号',
  status TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1启用 2禁用',
  last_login_at DATETIME NULL COMMENT '最后登录时间',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  UNIQUE KEY uk_username (username),
  KEY idx_status (status),
  KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB COMMENT='后台管理员账号';

CREATE TABLE sys_role (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  role_name VARCHAR(64) NOT NULL COMMENT '角色名称',
  role_code VARCHAR(64) NOT NULL COMMENT '角色编码',
  remark VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
  status TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1启用 2禁用',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  UNIQUE KEY uk_role_code (role_code),
  KEY idx_status (status),
  KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB COMMENT='后台角色';

CREATE TABLE sys_admin_role (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  admin_id BIGINT NOT NULL COMMENT '管理员ID',
  role_id BIGINT NOT NULL COMMENT '角色ID',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  UNIQUE KEY uk_admin_role (admin_id, role_id),
  KEY idx_role_id (role_id),
  KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB COMMENT='管理员角色关系';

CREATE TABLE sys_menu (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  parent_id BIGINT NOT NULL DEFAULT 0 COMMENT '父级ID',
  name VARCHAR(64) NOT NULL COMMENT '菜单/按钮名称',
  path VARCHAR(128) NOT NULL DEFAULT '' COMMENT '前端路由',
  component VARCHAR(128) NOT NULL DEFAULT '' COMMENT '前端组件',
  icon VARCHAR(64) NOT NULL DEFAULT '' COMMENT '图标',
  permission VARCHAR(128) NOT NULL DEFAULT '' COMMENT '权限标识',
  type TINYINT NOT NULL DEFAULT 1 COMMENT '类型：1菜单 2按钮',
  sort INT NOT NULL DEFAULT 0 COMMENT '排序',
  visible TINYINT NOT NULL DEFAULT 1 COMMENT '是否可见：1是 2否',
  status TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1启用 2禁用',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  KEY idx_parent_sort (parent_id, sort),
  KEY idx_permission (permission),
  KEY idx_type_status (type, status),
  KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB COMMENT='菜单与按钮权限';

CREATE TABLE sys_role_menu (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  role_id BIGINT NOT NULL COMMENT '角色ID',
  menu_id BIGINT NOT NULL COMMENT '菜单或按钮ID',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  UNIQUE KEY uk_role_menu (role_id, menu_id),
  KEY idx_menu_id (menu_id),
  KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB COMMENT='角色菜单按钮关系';

CREATE TABLE sys_login_log (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  admin_id BIGINT NOT NULL DEFAULT 0 COMMENT '管理员ID',
  username VARCHAR(64) NOT NULL DEFAULT '' COMMENT '账号',
  ip VARCHAR(64) NOT NULL DEFAULT '' COMMENT '登录IP',
  user_agent VARCHAR(255) NOT NULL DEFAULT '' COMMENT 'UA',
  status TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1成功 2失败',
  message VARCHAR(255) NOT NULL DEFAULT '' COMMENT '说明',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  KEY idx_admin_created (admin_id, created_at),
  KEY idx_username (username),
  KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB COMMENT='登录日志';

CREATE TABLE sys_operation_log (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  admin_id BIGINT NOT NULL DEFAULT 0 COMMENT '管理员ID',
  username VARCHAR(64) NOT NULL DEFAULT '' COMMENT '账号',
  module VARCHAR(64) NOT NULL DEFAULT '' COMMENT '模块',
  action VARCHAR(64) NOT NULL DEFAULT '' COMMENT '动作',
  request_uri VARCHAR(255) NOT NULL DEFAULT '' COMMENT '请求URI',
  request_body TEXT NULL COMMENT '请求体摘要',
  ip VARCHAR(64) NOT NULL DEFAULT '' COMMENT 'IP',
  result TINYINT NOT NULL DEFAULT 1 COMMENT '结果：1成功 2失败',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  KEY idx_admin_created (admin_id, created_at),
  KEY idx_module_action (module, action),
  KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB COMMENT='后台操作审计日志';

CREATE TABLE player_account (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  uid BIGINT NOT NULL COMMENT '玩家UID',
  mobile VARCHAR(32) NOT NULL DEFAULT '' COMMENT '手机号',
  channel_code VARCHAR(64) NOT NULL DEFAULT '' COMMENT '渠道标识',
  status TINYINT NOT NULL DEFAULT 1 COMMENT '账号状态：1正常 2封禁',
  mute_status TINYINT NOT NULL DEFAULT 1 COMMENT '禁言状态：1正常 2禁言',
  ban_reason VARCHAR(255) NOT NULL DEFAULT '' COMMENT '封禁/禁言原因',
  register_ip VARCHAR(64) NOT NULL DEFAULT '' COMMENT '注册IP',
  last_login_at DATETIME NULL COMMENT '最后登录时间',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  UNIQUE KEY uk_uid (uid),
  KEY idx_channel_created (channel_code, created_at),
  KEY idx_mobile (mobile),
  KEY idx_status (status),
  KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB COMMENT='玩家账号';

CREATE TABLE player_role (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  uid BIGINT NOT NULL COMMENT '玩家UID',
  role_name VARCHAR(64) NOT NULL COMMENT '角色名',
  server_id BIGINT NOT NULL COMMENT '区服ID',
  level INT NOT NULL DEFAULT 1 COMMENT '等级',
  vip_level INT NOT NULL DEFAULT 0 COMMENT 'VIP等级',
  power BIGINT NOT NULL DEFAULT 0 COMMENT '战力',
  status TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1正常 2冻结',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  KEY idx_uid (uid),
  KEY idx_server_level (server_id, level),
  KEY idx_level (level),
  KEY idx_deleted_at (deleted_at),
  KEY idx_welfare_filter (server_id, level, created_at)
) ENGINE=InnoDB COMMENT='玩家角色';

CREATE TABLE player_asset_snapshot (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  uid BIGINT NOT NULL COMMENT '玩家UID',
  role_id BIGINT NOT NULL COMMENT '角色ID',
  yuanbao BIGINT NOT NULL DEFAULT 0 COMMENT '元宝',
  gold BIGINT NOT NULL DEFAULT 0 COMMENT '金币',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  UNIQUE KEY uk_role_id (role_id),
  KEY idx_uid (uid),
  KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB COMMENT='玩家资产快照';

CREATE TABLE player_gm_log (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  uid BIGINT NOT NULL DEFAULT 0 COMMENT '玩家UID',
  role_id BIGINT NOT NULL DEFAULT 0 COMMENT '角色ID',
  admin_id BIGINT NOT NULL DEFAULT 0 COMMENT '管理员ID',
  action VARCHAR(64) NOT NULL COMMENT 'GM动作',
  reason VARCHAR(255) NOT NULL DEFAULT '' COMMENT '原因',
  detail JSON NULL COMMENT '详情',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  KEY idx_uid_created (uid, created_at),
  KEY idx_admin_created (admin_id, created_at),
  KEY idx_action (action),
  KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB COMMENT='玩家GM操作日志';

CREATE TABLE recharge_order (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  order_no VARCHAR(64) NOT NULL COMMENT '订单号',
  uid BIGINT NOT NULL COMMENT '玩家UID',
  channel_code VARCHAR(64) NOT NULL DEFAULT '' COMMENT '渠道',
  amount DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '金额',
  pay_status TINYINT NOT NULL DEFAULT 1 COMMENT '支付状态：1待支付 2已支付 3已退款',
  paid_at DATETIME NULL COMMENT '支付时间',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  UNIQUE KEY uk_order_no (order_no),
  KEY idx_uid_created (uid, created_at),
  KEY idx_channel_status (channel_code, pay_status),
  KEY idx_paid_at (paid_at),
  KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB COMMENT='充值订单';

CREATE TABLE refund_order (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  refund_no VARCHAR(64) NOT NULL COMMENT '退款单号',
  order_no VARCHAR(64) NOT NULL COMMENT '原订单号',
  uid BIGINT NOT NULL COMMENT '玩家UID',
  amount DECIMAL(10,2) NOT NULL DEFAULT 0.00 COMMENT '退款金额',
  reason VARCHAR(255) NOT NULL DEFAULT '' COMMENT '退款原因',
  admin_id BIGINT NOT NULL DEFAULT 0 COMMENT '操作员',
  status TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1成功 2失败',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  UNIQUE KEY uk_refund_no (refund_no),
  KEY idx_order_no (order_no),
  KEY idx_uid_created (uid, created_at),
  KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB COMMENT='退款订单';

CREATE TABLE game_mail (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  uid BIGINT NOT NULL DEFAULT 0 COMMENT '玩家UID，0表示全服邮件模板',
  role_id BIGINT NOT NULL DEFAULT 0 COMMENT '角色ID',
  server_id BIGINT NOT NULL DEFAULT 0 COMMENT '区服ID，0表示全服',
  title VARCHAR(128) NOT NULL COMMENT '邮件标题',
  content TEXT NOT NULL COMMENT '邮件正文',
  send_type TINYINT NOT NULL DEFAULT 1 COMMENT '发送类型：1单人 2单服 3全服 4福利任务',
  status TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1已发送 2草稿',
  welfare_task_id BIGINT NOT NULL DEFAULT 0 COMMENT '福利任务ID',
  admin_id BIGINT NOT NULL DEFAULT 0 COMMENT '操作员',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  KEY idx_uid_created (uid, created_at),
  KEY idx_server_created (server_id, created_at),
  KEY idx_welfare_task (welfare_task_id),
  KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB COMMENT='游戏邮件';

CREATE TABLE game_mail_item (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  mail_id BIGINT NOT NULL COMMENT '邮件ID',
  item_id BIGINT NOT NULL COMMENT '道具ID',
  item_name VARCHAR(64) NOT NULL DEFAULT '' COMMENT '道具名',
  amount BIGINT NOT NULL DEFAULT 0 COMMENT '数量',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  KEY idx_mail_id (mail_id),
  KEY idx_item_id (item_id),
  KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB COMMENT='游戏邮件附件';

CREATE TABLE game_announcement (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  title VARCHAR(128) NOT NULL COMMENT '公告标题',
  content TEXT NOT NULL COMMENT '公告内容',
  popup TINYINT NOT NULL DEFAULT 1 COMMENT '是否弹窗：1是 2否',
  status TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1上线 2下线',
  start_at DATETIME NULL COMMENT '开始时间',
  end_at DATETIME NULL COMMENT '结束时间',
  admin_id BIGINT NOT NULL DEFAULT 0 COMMENT '操作员',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  KEY idx_status_time (status, start_at, end_at),
  KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB COMMENT='全服公告';

CREATE TABLE game_server (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  server_name VARCHAR(64) NOT NULL COMMENT '区服名',
  server_no VARCHAR(64) NOT NULL COMMENT '区服编号',
  open_at DATETIME NULL COMMENT '开服时间',
  status TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1开启 2关闭',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  UNIQUE KEY uk_server_no (server_no),
  KEY idx_status (status),
  KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB COMMENT='游戏区服';

CREATE TABLE game_channel (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  channel_name VARCHAR(64) NOT NULL COMMENT '渠道名',
  channel_code VARCHAR(64) NOT NULL COMMENT '渠道标识',
  status TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1启用 2禁用',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  UNIQUE KEY uk_channel_code (channel_code),
  KEY idx_status (status),
  KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB COMMENT='渠道配置';

CREATE TABLE game_welfare_task (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  task_name VARCHAR(128) NOT NULL COMMENT '任务名称',
  scope_type TINYINT NOT NULL DEFAULT 1 COMMENT '范围：1全服 2指定渠道 3指定区服 4等级筛选 5失败玩家补发',
  channel_code VARCHAR(64) NOT NULL DEFAULT '' COMMENT '渠道标识',
  server_id BIGINT NOT NULL DEFAULT 0 COMMENT '区服ID',
  min_level INT NOT NULL DEFAULT 0 COMMENT '最低等级',
  target_uids TEXT NULL COMMENT '补发指定UID列表，英文逗号分隔',
  mail_title VARCHAR(128) NOT NULL COMMENT '邮件标题',
  mail_content TEXT NOT NULL COMMENT '邮件正文',
  exec_mode TINYINT NOT NULL DEFAULT 1 COMMENT '执行模式：1立即执行 2定时执行',
  execute_at DATETIME NOT NULL COMMENT '计划执行时间',
  limit_count INT NOT NULL DEFAULT 0 COMMENT '单次最多发放玩家数量，0不限制',
  status TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1待执行 2执行中 3执行完成 4执行失败 5已取消 6已中断',
  retry_from_task_id BIGINT NOT NULL DEFAULT 0 COMMENT '补发来源任务ID',
  total_count INT NOT NULL DEFAULT 0 COMMENT '总人数',
  success_count INT NOT NULL DEFAULT 0 COMMENT '成功人数',
  fail_count INT NOT NULL DEFAULT 0 COMMENT '失败人数',
  fail_reason VARCHAR(255) NOT NULL DEFAULT '' COMMENT '任务级失败原因',
  created_by BIGINT NOT NULL DEFAULT 0 COMMENT '创建人ID',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  KEY idx_status_execute (status, execute_at),
  KEY idx_scope_filter (scope_type, channel_code, server_id, min_level),
  KEY idx_retry_from (retry_from_task_id),
  KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB COMMENT='批量福利主任务表';

CREATE TABLE game_welfare_fail (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  task_id BIGINT NOT NULL COMMENT '福利任务ID',
  uid BIGINT NOT NULL COMMENT '玩家UID',
  role_id BIGINT NOT NULL DEFAULT 0 COMMENT '角色ID',
  reason VARCHAR(255) NOT NULL DEFAULT '' COMMENT '失败原因',
  retry_count INT NOT NULL DEFAULT 0 COMMENT '重试次数',
  status TINYINT NOT NULL DEFAULT 1 COMMENT '状态：1待补发 2补发成功 3补发失败',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  UNIQUE KEY uk_task_uid (task_id, uid),
  KEY idx_task_status (task_id, status),
  KEY idx_uid (uid),
  KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB COMMENT='福利发放失败明细表';

CREATE TABLE game_welfare_item (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  task_id BIGINT NOT NULL COMMENT '福利任务ID',
  item_id BIGINT NOT NULL COMMENT '道具ID',
  item_name VARCHAR(64) NOT NULL DEFAULT '' COMMENT '道具名',
  amount BIGINT NOT NULL DEFAULT 0 COMMENT '数量',
  operator VARCHAR(64) NOT NULL DEFAULT '' COMMENT '操作人',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  deleted_at DATETIME NULL,
  KEY idx_task_id (task_id),
  KEY idx_item_id (item_id),
  KEY idx_deleted_at (deleted_at)
) ENGINE=InnoDB COMMENT='任务绑定道具中间表';

INSERT INTO sys_admin (id, username, password, nickname, mobile, status, operator)
VALUES (1, 'admin', '123456', '超级管理员', '13800000000', 1, 'system');

INSERT INTO sys_role (id, role_name, role_code, remark, status, operator)
VALUES (1, '超级管理员', 'super_admin', '内置全部权限', 1, 'system');

INSERT INTO sys_admin_role (admin_id, role_id, operator) VALUES (1, 1, 'system');

INSERT INTO sys_menu (id, parent_id, name, path, component, icon, permission, type, sort, visible, status, operator) VALUES
(1, 0, '首页看板', '/dashboard', 'Dashboard', 'DataLine', 'dashboard:view', 1, 10, 1, 1, 'system'),
(10, 0, '系统权限', '/system', 'Layout', 'Setting', 'system:view', 1, 20, 1, 1, 'system'),
(11, 10, '管理员账号', '/system/admins', 'system/AdminList', 'User', 'system:admin:view', 1, 21, 1, 1, 'system'),
(12, 10, '角色管理', '/system/roles', 'system/RoleList', 'UserFilled', 'system:role:view', 1, 22, 1, 1, 'system'),
(13, 10, '菜单管理', '/system/menus', 'system/MenuList', 'Menu', 'system:menu:view', 1, 23, 1, 1, 'system'),
(14, 10, '个人中心', '/system/profile', 'system/Profile', 'Avatar', 'system:profile:view', 1, 24, 1, 1, 'system'),
(20, 0, '玩家管理', '/player', 'Layout', 'User', 'player:view', 1, 30, 1, 1, 'system'),
(21, 20, '玩家账号', '/player/accounts', 'player/AccountList', 'User', 'player:account:view', 1, 31, 1, 1, 'system'),
(22, 20, '角色列表', '/player/roles', 'player/RoleList', 'Avatar', 'player:role:view', 1, 32, 1, 1, 'system'),
(23, 20, '玩家日志', '/player/logs', 'player/PlayerLog', 'Document', 'player:log:view', 1, 33, 1, 1, 'system'),
(30, 0, '充值财务', '/order', 'Layout', 'Money', 'order:view', 1, 40, 1, 1, 'system'),
(31, 30, '充值订单', '/order/recharges', 'order/RechargeList', 'Tickets', 'order:recharge:view', 1, 41, 1, 1, 'system'),
(40, 0, 'GM工具', '/gm', 'Layout', 'Tools', 'gm:view', 1, 50, 1, 1, 'system'),
(41, 40, '道具发放', '/gm/items', 'gm/ItemSend', 'Present', 'gm:item:view', 1, 51, 1, 1, 'system'),
(42, 40, '游戏邮件', '/gm/mails', 'gm/MailSend', 'Message', 'gm:mail:view', 1, 52, 1, 1, 'system'),
(43, 40, '全服公告', '/gm/announcements', 'gm/AnnouncementList', 'Bell', 'gm:announcement:view', 1, 53, 1, 1, 'system'),
(50, 0, '区服渠道', '/server', 'Layout', 'Connection', 'server:view', 1, 60, 1, 1, 'system'),
(51, 50, '游戏区服', '/server/list', 'server/ServerList', 'Connection', 'server:list:view', 1, 61, 1, 1, 'system'),
(52, 50, '渠道配置', '/server/channels', 'server/ChannelList', 'Grid', 'server:channel:view', 1, 62, 1, 1, 'system'),
(60, 0, '福利任务', '/welfare', 'Layout', 'Gift', 'welfare:view', 1, 70, 1, 1, 'system'),
(61, 60, '批量福利任务', '/welfare/tasks', 'welfare/WelfareTaskList', 'Gift', 'welfare:task:view', 1, 71, 1, 1, 'system'),
(1011, 11, '新增管理员', '', '', '', 'system:admin:create', 2, 1, 2, 1, 'system'),
(1012, 11, '编辑管理员', '', '', '', 'system:admin:update', 2, 2, 2, 1, 'system'),
(1013, 11, '禁用管理员', '', '', '', 'system:admin:disable', 2, 3, 2, 1, 'system'),
(1021, 12, '绑定权限', '', '', '', 'system:role:bind', 2, 1, 2, 1, 'system'),
(2021, 21, '封禁解封', '', '', '', 'player:account:status', 2, 1, 2, 1, 'system'),
(3031, 31, '订单退款', '', '', '', 'order:recharge:refund', 2, 1, 2, 1, 'system'),
(4041, 41, '发放道具', '', '', '', 'gm:item:send', 2, 1, 2, 1, 'system'),
(4042, 42, '发送邮件', '', '', '', 'gm:mail:send', 2, 1, 2, 1, 'system'),
(6061, 61, '创建福利任务', '', '', '', 'welfare:task:create', 2, 1, 2, 1, 'system'),
(6062, 61, '取消福利任务', '', '', '', 'welfare:task:cancel', 2, 2, 2, 1, 'system'),
(6063, 61, '补发失败玩家', '', '', '', 'welfare:task:retry', 2, 3, 2, 1, 'system');

INSERT INTO sys_role_menu (role_id, menu_id, operator)
SELECT 1, id, 'system' FROM sys_menu;

INSERT INTO game_channel (channel_name, channel_code, status, operator) VALUES
('官方渠道', 'official', 1, 'system'),
('安卓渠道', 'android', 1, 'system'),
('iOS渠道', 'ios', 1, 'system');

INSERT INTO game_server (server_name, server_no, open_at, status, operator) VALUES
('一区·星火', 's1', NOW(), 1, 'system'),
('二区·远征', 's2', NOW(), 1, 'system');

INSERT INTO player_account (uid, mobile, channel_code, status, mute_status, register_ip, last_login_at, operator) VALUES
(100001, '13900000001', 'official', 1, 1, '127.0.0.1', NOW(), 'system'),
(100002, '13900000002', 'android', 1, 1, '127.0.0.1', NOW(), 'system'),
(100003, '13900000003', 'ios', 1, 1, '127.0.0.1', NOW(), 'system');

INSERT INTO player_role (uid, role_name, server_id, level, vip_level, power, operator) VALUES
(100001, '星火剑士', 1, 35, 3, 128000, 'system'),
(100002, '远征法师', 1, 18, 1, 52000, 'system'),
(100003, '苍穹游侠', 2, 50, 6, 330000, 'system');

INSERT INTO player_asset_snapshot (uid, role_id, yuanbao, gold, operator)
SELECT uid, id, 1000, 50000, 'system' FROM player_role;

INSERT INTO recharge_order (order_no, uid, channel_code, amount, pay_status, paid_at, operator) VALUES
('PAY202606230001', 100001, 'official', 98.00, 2, NOW(), 'system'),
('PAY202606230002', 100002, 'android', 30.00, 2, NOW(), 'system'),
('PAY202606220001', 100003, 'ios', 648.00, 2, DATE_SUB(NOW(), INTERVAL 1 DAY), 'system');

SET FOREIGN_KEY_CHECKS = 1;
