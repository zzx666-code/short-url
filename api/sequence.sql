CREATE TABLE `sequence` (
                            `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT COMMENT '自增主键',
                            `stub` varchar(1) NOT NULL COMMENT '占位字段',
                            `timestamp` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '时间戳',
                            PRIMARY KEY (`id`),
                            UNIQUE KEY `idx_uniq_stub` (`stub`)
) ENGINE=MyISAM DEFAULT CHARSET=utf8 COMMENT='序号表';
