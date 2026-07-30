CREATE TABLE `short_url_map` (
                                 `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '主键',
                                 `create_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
                                 `create_by` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '创建者',
                                 `is_del` TINYINT UNSIGNED NOT NULL DEFAULT '0' COMMENT '是否删除: 0正常 1删除',
                                 `status` TINYINT UNSIGNED NOT NULL DEFAULT '1' COMMENT '短链状态: 1启用 2禁用',

                                 `lurl` VARCHAR(2048) DEFAULT NULL COMMENT '长链接',
                                 `md5` char(32) DEFAULT NULL COMMENT '长链接MD5',
                                 `surl` VARCHAR(11) DEFAULT NULL COMMENT '短链接',
                                 `expire_at` DATETIME DEFAULT NULL COMMENT '过期时间, NULL表示永久有效',
                                 `disabled_at` DATETIME DEFAULT NULL COMMENT '手动禁用时间',

                                 PRIMARY KEY (`id`),
                                 INDEX `idx_is_del` (`is_del`),
                                 INDEX `idx_status` (`status`),
                                 INDEX `idx_expire_at` (`expire_at`),
                                 UNIQUE KEY `uniq_lurl` (`md5`),
                                 UNIQUE KEY `uniq_surl` (`surl`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='长短链映射表';
