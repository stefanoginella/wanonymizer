-- MySQL dump 10.13  Distrib 8.4.3, for Linux (x86_64)
--
-- Host: localhost    Database: wordpress
-- ------------------------------------------------------
-- Server version	8.4.3

/*!40101 SET NAMES utf8mb4 */;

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
  `acme_note` text,
  PRIMARY KEY (`ID`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

LOCK TABLES `wp_users` WRITE;
INSERT INTO `wp_users` VALUES (1,'rcnry_kai','$P$Brcnry-kai.pass','rcnry-kai','scnry.kai@scnry-mail.it','https://rcnry-kai.test','2020-01-02 03:04:05','',0,'Rcnry Kai Display','Kcnry note ORD-58213 of 2026-11-30, v1.2.3.4, 19.99 EUR, kcnry@example.com, 10.1.2.3 stays; mail Scnry.Kai@Scnry-Mail.IT, call +39 312 345 6789 or 020 7946 0123, from 93.184.216.34 and 2a00:1450:4001:82a::200e, key @@token-stripe@@ ok.'),(2,'rcnry_lou','$P$Brcnry-lou.pass','rcnry-lou','rcnry.lou@mail.test','https://rcnry-lou.test','2020-01-02 03:04:05','',0,'Rcnry Lou Display','Rcnry Kai Display');
UNLOCK TABLES;

--
-- Table structure for table `wp_options`
--

DROP TABLE IF EXISTS `wp_options`;
CREATE TABLE `wp_options` (
  `option_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `option_name` varchar(191) NOT NULL DEFAULT '',
  `option_value` longtext NOT NULL,
  `autoload` varchar(20) NOT NULL DEFAULT 'yes',
  PRIMARY KEY (`option_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

LOCK TABLES `wp_options` WRITE;
INSERT INTO `wp_options` VALUES (1,'acme_note','Kcnry note ORD-58213 of 2026-11-30, v1.2.3.4, 19.99 EUR, kcnry@example.com, 10.1.2.3 stays; mail Scnry.Kai@Scnry-Mail.IT, call +39 312 345 6789 or 020 7946 0123, from 93.184.216.34 and 2a00:1450:4001:82a::200e, key @@token-stripe@@ ok.','no'),(2,'acme_who','rcnry_kai','no');
UNLOCK TABLES;

--
-- Table structure for table `wp_usermeta`
--

DROP TABLE IF EXISTS `wp_usermeta`;
CREATE TABLE `wp_usermeta` (
  `umeta_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL DEFAULT '0',
  `meta_key` varchar(255) DEFAULT NULL,
  `meta_value` longtext,
  PRIMARY KEY (`umeta_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

LOCK TABLES `wp_usermeta` WRITE;
INSERT INTO `wp_usermeta` VALUES (1,1,'acme_note','Kcnry note ORD-58213 of 2026-11-30, v1.2.3.4, 19.99 EUR, kcnry@example.com, 10.1.2.3 stays; mail Scnry.Kai@Scnry-Mail.IT, call +39 312 345 6789 or 020 7946 0123, from 93.184.216.34 and 2a00:1450:4001:82a::200e, key @@token-stripe@@ ok.'),(2,1,'acme_who','SCNRY.KAI@SCNRY-MAIL.IT');
UNLOCK TABLES;

--
-- Table structure for table `wp_postmeta`
--

DROP TABLE IF EXISTS `wp_postmeta`;
CREATE TABLE `wp_postmeta` (
  `meta_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `post_id` bigint unsigned NOT NULL DEFAULT '0',
  `meta_key` varchar(255) DEFAULT NULL,
  `meta_value` longtext,
  PRIMARY KEY (`meta_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

LOCK TABLES `wp_postmeta` WRITE;
INSERT INTO `wp_postmeta` VALUES (1,1,'acme_note','Kcnry note ORD-58213 of 2026-11-30, v1.2.3.4, 19.99 EUR, kcnry@example.com, 10.1.2.3 stays; mail Scnry.Kai@Scnry-Mail.IT, call +39 312 345 6789 or 020 7946 0123, from 93.184.216.34 and 2a00:1450:4001:82a::200e, key @@token-stripe@@ ok.'),(2,1,'acme_who','rcnry kai display');
UNLOCK TABLES;

--
-- Table structure for table `wp_commentmeta`
--

DROP TABLE IF EXISTS `wp_commentmeta`;
CREATE TABLE `wp_commentmeta` (
  `meta_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `comment_id` bigint unsigned NOT NULL DEFAULT '0',
  `meta_key` varchar(255) DEFAULT NULL,
  `meta_value` longtext,
  PRIMARY KEY (`meta_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

LOCK TABLES `wp_commentmeta` WRITE;
INSERT INTO `wp_commentmeta` VALUES (1,1,'acme_note','Kcnry note ORD-58213 of 2026-11-30, v1.2.3.4, 19.99 EUR, kcnry@example.com, 10.1.2.3 stays; mail Scnry.Kai@Scnry-Mail.IT, call +39 312 345 6789 or 020 7946 0123, from 93.184.216.34 and 2a00:1450:4001:82a::200e, key @@token-stripe@@ ok.'),(2,1,'acme_who','https://rcnry-kai.test');
UNLOCK TABLES;

--
-- Table structure for table `wp_termmeta`
--

DROP TABLE IF EXISTS `wp_termmeta`;
CREATE TABLE `wp_termmeta` (
  `meta_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `term_id` bigint unsigned NOT NULL DEFAULT '0',
  `meta_key` varchar(255) DEFAULT NULL,
  `meta_value` longtext,
  PRIMARY KEY (`meta_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

LOCK TABLES `wp_termmeta` WRITE;
INSERT INTO `wp_termmeta` VALUES (1,1,'acme_note','Kcnry note ORD-58213 of 2026-11-30, v1.2.3.4, 19.99 EUR, kcnry@example.com, 10.1.2.3 stays; mail Scnry.Kai@Scnry-Mail.IT, call +39 312 345 6789 or 020 7946 0123, from 93.184.216.34 and 2a00:1450:4001:82a::200e, key @@token-stripe@@ ok.'),(2,1,'acme_who','Rcnry_Kai');
UNLOCK TABLES;

--
-- Table structure for table `wp_2_options`
--

DROP TABLE IF EXISTS `wp_2_options`;
CREATE TABLE `wp_2_options` (
  `option_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `option_name` varchar(191) NOT NULL DEFAULT '',
  `option_value` longtext NOT NULL,
  `autoload` varchar(20) NOT NULL DEFAULT 'yes',
  PRIMARY KEY (`option_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

LOCK TABLES `wp_2_options` WRITE;
INSERT INTO `wp_2_options` VALUES (1,'acme_note','Kcnry note ORD-58213 of 2026-11-30, v1.2.3.4, 19.99 EUR, kcnry@example.com, 10.1.2.3 stays; mail Scnry.Kai@Scnry-Mail.IT, call +39 312 345 6789 or 020 7946 0123, from 93.184.216.34 and 2a00:1450:4001:82a::200e, key @@token-stripe@@ ok.','no'),(2,'acme_who','https://RCNRY-KAI.test','no');
UNLOCK TABLES;

--
-- Table structure for table `wp_sitemeta`
--

DROP TABLE IF EXISTS `wp_sitemeta`;
CREATE TABLE `wp_sitemeta` (
  `meta_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `site_id` bigint unsigned NOT NULL DEFAULT '0',
  `meta_key` varchar(255) DEFAULT NULL,
  `meta_value` longtext,
  PRIMARY KEY (`meta_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

LOCK TABLES `wp_sitemeta` WRITE;
INSERT INTO `wp_sitemeta` VALUES (1,1,'acme_note','Kcnry note ORD-58213 of 2026-11-30, v1.2.3.4, 19.99 EUR, kcnry@example.com, 10.1.2.3 stays; mail Scnry.Kai@Scnry-Mail.IT, call +39 312 345 6789 or 020 7946 0123, from 93.184.216.34 and 2a00:1450:4001:82a::200e, key @@token-stripe@@ ok.'),(2,1,'acme_who','RCNRY KAI DISPLAY');
UNLOCK TABLES;

--
-- Table structure for table `wp_blogmeta`
--

DROP TABLE IF EXISTS `wp_blogmeta`;
CREATE TABLE `wp_blogmeta` (
  `meta_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `blog_id` bigint unsigned NOT NULL DEFAULT '0',
  `meta_key` varchar(255) DEFAULT NULL,
  `meta_value` longtext,
  PRIMARY KEY (`meta_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

LOCK TABLES `wp_blogmeta` WRITE;
INSERT INTO `wp_blogmeta` VALUES (1,1,'acme_note','Kcnry note ORD-58213 of 2026-11-30, v1.2.3.4, 19.99 EUR, kcnry@example.com, 10.1.2.3 stays; mail Scnry.Kai@Scnry-Mail.IT, call +39 312 345 6789 or 020 7946 0123, from 93.184.216.34 and 2a00:1450:4001:82a::200e, key @@token-stripe@@ ok.'),(2,1,'acme_who','scnry.kai@scnry-mail.it');
UNLOCK TABLES;

--
-- Table structure for table `wp_terms`
--

DROP TABLE IF EXISTS `wp_terms`;
CREATE TABLE `wp_terms` (
  `term_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(200) NOT NULL DEFAULT '',
  `slug` varchar(200) NOT NULL DEFAULT '',
  `term_group` bigint NOT NULL DEFAULT '0',
  `acme_note` text,
  PRIMARY KEY (`term_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

LOCK TABLES `wp_terms` WRITE;
INSERT INTO `wp_terms` VALUES (1,'Kcnry Term','kcnry-term',0,'Kcnry note ORD-58213 of 2026-11-30, v1.2.3.4, 19.99 EUR, kcnry@example.com, 10.1.2.3 stays; mail Scnry.Kai@Scnry-Mail.IT, call +39 312 345 6789 or 020 7946 0123, from 93.184.216.34 and 2a00:1450:4001:82a::200e, key @@token-stripe@@ ok.'),(2,'Kcnry Tag','kcnry-tag',0,'scnry.kai@scnry-mail.it');
UNLOCK TABLES;

--
-- Table structure for table `wp_posts`
--

DROP TABLE IF EXISTS `wp_posts`;
CREATE TABLE `wp_posts` (
  `ID` bigint unsigned NOT NULL AUTO_INCREMENT,
  `post_author` bigint unsigned NOT NULL DEFAULT '0',
  `post_date` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `post_date_gmt` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `post_content` longtext NOT NULL,
  `post_title` text NOT NULL,
  `post_excerpt` text NOT NULL,
  `post_status` varchar(20) NOT NULL DEFAULT 'publish',
  `comment_status` varchar(20) NOT NULL DEFAULT 'open',
  `ping_status` varchar(20) NOT NULL DEFAULT 'open',
  `post_password` varchar(255) NOT NULL DEFAULT '',
  `post_name` varchar(200) NOT NULL DEFAULT '',
  `to_ping` text NOT NULL,
  `pinged` text NOT NULL,
  `post_modified` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `post_modified_gmt` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `post_content_filtered` longtext NOT NULL,
  `post_parent` bigint unsigned NOT NULL DEFAULT '0',
  `guid` varchar(255) NOT NULL DEFAULT '',
  `menu_order` int NOT NULL DEFAULT '0',
  `post_type` varchar(20) NOT NULL DEFAULT 'post',
  `post_mime_type` varchar(100) NOT NULL DEFAULT '',
  `comment_count` bigint NOT NULL DEFAULT '0',
  PRIMARY KEY (`ID`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

LOCK TABLES `wp_posts` WRITE;
INSERT INTO `wp_posts` VALUES (1,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','Kcnry note ORD-58213 of 2026-11-30, v1.2.3.4, 19.99 EUR, kcnry@example.com, 10.1.2.3 stays; mail Scnry.Kai@Scnry-Mail.IT, call +39 312 345 6789 or 020 7946 0123, from 93.184.216.34 and 2a00:1450:4001:82a::200e, key @@token-stripe@@ ok.','Kcnry post title','','publish','open','open','','kcnry-post-1','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=1',0,'post','',0);
UNLOCK TABLES;

--
-- Table structure for table `wp_acme_log`
--

DROP TABLE IF EXISTS `wp_acme_log`;
CREATE TABLE `wp_acme_log` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `note` text NOT NULL,
  `who` varchar(191) NOT NULL DEFAULT '',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

LOCK TABLES `wp_acme_log` WRITE;
INSERT INTO `wp_acme_log` VALUES (1,'Kcnry note ORD-58213 of 2026-11-30, v1.2.3.4, 19.99 EUR, kcnry@example.com, 10.1.2.3 stays; mail Scnry.Kai@Scnry-Mail.IT, call +39 312 345 6789 or 020 7946 0123, from 93.184.216.34 and 2a00:1450:4001:82a::200e, key @@token-stripe@@ ok.','RCNRY_KAI'),(2,'Kcnry plain note','https://rcnry-kai.test');
UNLOCK TABLES;

-- Dump completed on 2026-12-06 10:00:00
