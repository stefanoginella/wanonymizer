-- Adminer 6.3.1 MySQL 8.4.3 dump

SET NAMES utf8;
SET time_zone = '+00:00';
SET foreign_key_checks = 0;
SET sql_mode = 'NO_AUTO_VALUE_ON_ZERO';

DROP TABLE IF EXISTS `shop_users`;
CREATE TABLE `shop_users` (
  `ID` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `user_login` varchar(60) NOT NULL DEFAULT '',
  `user_pass` varchar(255) NOT NULL DEFAULT '',
  `user_nicename` varchar(50) NOT NULL DEFAULT '',
  `user_email` varchar(100) NOT NULL DEFAULT '',
  `user_url` varchar(100) NOT NULL DEFAULT '',
  `user_registered` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `user_activation_key` varchar(255) NOT NULL DEFAULT '',
  `user_status` int(11) NOT NULL DEFAULT 0,
  `display_name` varchar(250) NOT NULL DEFAULT '',
  PRIMARY KEY (`ID`),
  KEY `user_login_key` (`user_login`),
  KEY `user_nicename` (`user_nicename`),
  KEY `user_email` (`user_email`)
) ENGINE=InnoDB AUTO_INCREMENT=9303 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

INSERT INTO `shop_users` (`ID`, `user_login`, `user_pass`, `user_nicename`, `user_email`, `user_url`, `user_registered`, `user_activation_key`, `user_status`, `display_name`) VALUES
(9301,	{{login rcnry_max 60}},	{{pass 255}},	{{slug rcnry_max 50}},	{{email rcnry.max@mail.test 100 rcnry_max}},	{{url 100}},	'2014-07-08 09:10:11',	'',	0,	{{name rcnry_max 250}}),
(9302,	{{login rcnry_ned 60}},	{{pass 255}},	{{slug rcnry_ned 50}},	{{email rcnry.ned@mail.test 100 rcnry_ned}},	{{url 100}},	'2014-07-09 09:10:11',	'',	0,	{{name rcnry_ned 250}})
ON DUPLICATE KEY UPDATE `ID` = VALUES(`ID`), `user_login` = VALUES(`user_login`), `user_pass` = VALUES(`user_pass`), `user_nicename` = VALUES(`user_nicename`), `user_email` = VALUES(`user_email`), `user_url` = VALUES(`user_url`), `user_registered` = VALUES(`user_registered`), `user_activation_key` = VALUES(`user_activation_key`), `user_status` = VALUES(`user_status`), `display_name` = VALUES(`display_name`);

DROP TABLE IF EXISTS `wp_acme_queue`;
CREATE TABLE `wp_acme_queue` (
  `id` int(10) unsigned NOT NULL AUTO_INCREMENT,
  `job` varchar(191) NOT NULL,
  `payload` blob DEFAULT NULL,
  `created` datetime DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

DELIMITER ;;

CREATE TRIGGER `acme_queue_created` BEFORE INSERT ON `wp_acme_queue` FOR EACH ROW
BEGIN
  SET NEW.created = NOW();
END;;

DELIMITER ;

INSERT INTO `wp_acme_queue` (`id`, `job`, `payload`, `created`) VALUES
(1,	'xcnry-job-one',	X'78636e7279ff',	'2023-02-03 04:05:06'),
(2,	'xcnry-job-two',	NULL,	'2023-02-04 04:05:06')
ON DUPLICATE KEY UPDATE `id` = VALUES(`id`), `job` = VALUES(`job`), `payload` = VALUES(`payload`), `created` = VALUES(`created`);

DROP TABLE IF EXISTS `wp_users`;
CREATE TABLE `wp_users` (
  `ID` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `user_login` varchar(60) NOT NULL DEFAULT '',
  `user_pass` varchar(255) NOT NULL DEFAULT '',
  `user_nicename` varchar(50) NOT NULL DEFAULT '',
  `user_email` varchar(100) NOT NULL DEFAULT '',
  `user_url` varchar(100) NOT NULL DEFAULT '',
  `user_registered` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `user_activation_key` varchar(255) NOT NULL DEFAULT '',
  `user_status` int(11) NOT NULL DEFAULT 0,
  `display_name` varchar(250) NOT NULL DEFAULT '',
  `acme_token` varbinary(16) DEFAULT NULL,
  PRIMARY KEY (`ID`),
  KEY `user_login_key` (`user_login`),
  KEY `user_nicename` (`user_nicename`),
  KEY `user_email` (`user_email`)
) ENGINE=InnoDB AUTO_INCREMENT=7604 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

INSERT INTO `wp_users` (`ID`, `user_login`, `user_pass`, `user_nicename`, `user_email`, `user_url`, `user_registered`, `user_activation_key`, `user_status`, `display_name`, `acme_token`) VALUES
(7601,	{{login rcnry_nia 60}},	{{pass 255}},	{{slug rcnry_nia 50}},	{{email rcnry.nia@mail.test 100 rcnry_nia}},	{{url 100}},	'2013-08-09 10:11:12',	'',	0,	{{name rcnry_nia 250}},	X'6b636e7279ff00'),
(7602,	{{login rcnry_oto 60}},	{{pass 255}},	{{slug rcnry_oto 50}},	{{email rcnry.oto@mail.test 100 rcnry_oto}},	{{url 100}},	'2013-08-10 10:11:12',	'',	0,	{{name rcnry_oto 250}},	NULL),
(7603,	{{login rcnry_pia 60}},	{{pass 255}},	{{slug rcnry_pia 50}},	{{email rcnry.pia@mail.test 100 rcnry_pia}},	'',	'2013-08-11 10:11:12',	'',	0,	{{name rcnry_pia 250}},	'')
ON DUPLICATE KEY UPDATE `ID` = VALUES(`ID`), `user_login` = VALUES(`user_login`), `user_pass` = VALUES(`user_pass`), `user_nicename` = VALUES(`user_nicename`), `user_email` = VALUES(`user_email`), `user_url` = VALUES(`user_url`), `user_registered` = VALUES(`user_registered`), `user_activation_key` = VALUES(`user_activation_key`), `user_status` = VALUES(`user_status`), `display_name` = VALUES(`display_name`), `acme_token` = VALUES(`acme_token`);

-- 2026-11-27 10:00:00 UTC
