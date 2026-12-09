CREATE DATABASE IF NOT EXISTS `shortlink`
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

USE `shortlink`;

CREATE TABLE IF NOT EXISTS `short_links` (
  `code` VARCHAR(32) NOT NULL,
  `url` VARCHAR(2048) NOT NULL,
  `clicks` BIGINT UNSIGNED NOT NULL DEFAULT 0,
  `created_at` TIMESTAMP(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `expires_at` TIMESTAMP(6) NULL DEFAULT NULL,
  PRIMARY KEY (`code`),
  KEY `idx_short_links_expires_at` (`expires_at`)
) ENGINE=InnoDB
  DEFAULT CHARSET=utf8mb4
  COLLATE=utf8mb4_unicode_ci;
