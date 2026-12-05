-- MySQL dump 10.13  Distrib 8.4.3, for Linux (x86_64)
--
-- Host: localhost    Database: wordpress
-- ------------------------------------------------------
-- Server version	8.4.3

/*!40101 SET NAMES utf8mb4 */;

--
-- Table structure for table `wp_acme_audit`
--

DROP TABLE IF EXISTS `wp_acme_audit`;
CREATE TABLE `wp_acme_audit` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `ref` varchar(191) NOT NULL DEFAULT '',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

LOCK TABLES `wp_acme_audit` WRITE;
INSERT INTO `wp_acme_audit` VALUES (1,{{known login rcnry_ada 191 rcnry_ada}}),(2,{{known email rcnry.ada@mail.test 191 RCNRY.ADA@MAIL.TEST}}),(3,{{known name rcnry_ada 191 rcnry ada display}}),(4,{{known url rcnry_ada 191 https://rcnry-ada.test}}),(5,'note by rcnry_ada today');
UNLOCK TABLES;

--
-- Table structure for table `wp_users`
--

DROP TABLE IF EXISTS `wp_users`;
CREATE TABLE `wp_users` (
  `ID` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_login` varchar(60) NOT NULL DEFAULT '',
  `user_pass` varchar(255) NOT NULL DEFAULT '',
  `user_nicename` varchar(50) NOT NULL DEFAULT '',
  `user_email` varchar(100) NOT NULL DEFAULT '',
  `user_url` varchar(100) NOT NULL DEFAULT '',
  `user_registered` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `user_activation_key` varchar(255) NOT NULL DEFAULT '',
  `user_status` int NOT NULL DEFAULT '0',
  `display_name` varchar(250) NOT NULL DEFAULT '',
  PRIMARY KEY (`ID`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

LOCK TABLES `wp_users` WRITE;
INSERT INTO `wp_users` VALUES (1,{{login rcnry_ada 60}},{{pass 255}},{{slug rcnry_ada 50}},{{email rcnry.ada@mail.test 100}},{{url 100 rcnry_ada}},'2020-01-02 03:04:05','',0,{{name rcnry_ada 250}}),(2,{{login rcnry_bea 60}},{{pass 255}},{{slug rcnry_bea 50}},{{email rcnry.bea@mail.test 100}},{{url 100 rcnry_bea}},'2020-01-02 03:04:05','',0,{{name rcnry_bea 250}});
UNLOCK TABLES;

--
-- Table structure for table `wp_wpforms_entries`
--

DROP TABLE IF EXISTS `wp_wpforms_entries`;
CREATE TABLE `wp_wpforms_entries` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `ref` varchar(191) NOT NULL DEFAULT '',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

LOCK TABLES `wp_wpforms_entries` WRITE;
INSERT INTO `wp_wpforms_entries` VALUES (1,{{login rcnry_bea 191}}),(2,{{email rcnry.bea@mail.test 191}}),(3,{{name rcnry_bea 191}}),(4,{{url 191 rcnry_bea}}),(5,'by rcnry_bea');
UNLOCK TABLES;

-- Dump completed on 2026-12-05 10:00:00
