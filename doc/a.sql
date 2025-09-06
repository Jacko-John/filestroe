podman run --name mysql-slave -p 3307:3306 -e MYSQL_ROOT_PASSWORD=123456 -v /home/jacko/FILES/FileStore/slave.cnf:/etc/mysql/conf.d/replication.cnf:Z --network mysql -d mysql
podman run --name mysql-master -p 3306:3306 -e MYSQL_ROOT_PASSWORD=123456 -v /home/jacko/FILES/FileStore/master.cnf:/etc/mysql/conf.d/master.cnf:Z --network mysql -d mysql

mysql -uroot -h127.0.0.1 -P3306 -p

CREATE USER 'reader'@'%' IDENTIFIED BY '123456';
GRANT REPLICATION SLAVE ON *.* TO 'reader'@'%';
ALTER USER 'reader'@'%' REQUIRE SSL;
FLUSH PRIVILEGES;

show binary log status;

change replication source to source_host='mysql-master', source_user='reader', source_password='123456', source_log_file='binlog.000002', source_log_pos=2328, source_ssl=1, SOURCE_SSL_VERIFY_SERVER_CERT = 0;

create table filemeta ( 
    `id` int not null auto_increment,
    `sha1` char(40) not null default '' comment '文件hash',
    `name` varchar(256) not null default '' comment '文件名',
    `size` bigint not null default 0 comment '文件大小',
    `addr` varchar(1024) not null default '' comment '文件地址',
    `create_at` datetime not null default Now() comment '创建时间',
    `update_at` datetime not null default Now() on update Now() comment '更新时间',
    `status` tinyint not null default 0 comment '文件状态，0-正常，1-删除，2-禁用',
    `ext1` int default 0 comment '扩展字段1',
    `ext2` text comment '扩展字段2',
    primary key (`id`),
    unique index `idx_file_sha1` (`sha1`),
    index `idx_file_name` (`name`)
) engine=innodb default charset=utf8 comment='文件元数据表';

ALTER TABLE filemeta ADD INDEX idx_status_create_at (`status`, `create_at` DESC);

create table user (
    `id` int not null auto_increment,
    `name` varchar(64) not null default '' comment '用户名',
    `password` varchar(256) not null default '' comment '密码',
    `email` varchar(128) not null default '' comment '邮箱',
    `phone` varchar(32) not null default '' comment '手机号',
    `email_verified` tinyint not null default 0 comment '邮箱已验证',
    `phone_verified` tinyint not null default 0 comment '手机已验证',
    `signup_at` datetime not null default Now() comment '创建时间',
    `last_active_at` datetime not null default Now() on update Now() comment '最后活跃时间',
    `profile` text comment '用户资料',
    `status` tinyint not null default 0 comment '用户状态，0-正常，1-删除，2-禁用',
    `ext1` int default 0 comment '扩展字段1',
    `ext2` text comment '扩展字段2',
    primary key (`id`),
    -- unique index `idx_user_phone` (`phone`)
) auto_increment=1000 default charset=utf8 comment='用户表';

ALTER TABLE user ADD UNIQUE INDEX idx_user_name (`name`);

create table `user_file` (
    `id` int not null auto_increment,
    `user_id` int not null comment '用户ID',
    `file_sha1` char(40) not null comment '文件hash',
    `user_name` varchar(64) not null default '' comment '用户名',
    `file_name` varchar(256) not null default '' comment '文件名',
    `file_size` bigint not null default 0 comment '文件大小',
    `upload_at` datetime not null default Now() comment '上传时间',
    `last_update_at` datetime not null default Now() on update Now() comment '最后更新时间',
    `status` tinyint not null default 0 comment '文件状态，0-正常，1-删除，2-禁用',
    primary key (`id`),
    unique index `idx_user_file` (`file_sha1`, `user_id`),
    index `idx_user_status_upload_id` (`user_id`, `status`, `upload_at` DESC)
) engine=innodb default charset=utf8 comment='用户文件关联表';
