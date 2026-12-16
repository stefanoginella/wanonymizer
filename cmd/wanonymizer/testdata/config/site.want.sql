-- MySQL dump 10.13  Distrib 8.4.3, for Linux (x86_64)
--
-- Host: localhost    Database: wordpress
-- ------------------------------------------------------
-- Server version	8.4.3

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `wp_acme_cache`
--

DROP TABLE IF EXISTS `wp_acme_cache`;
CREATE TABLE `wp_acme_cache` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `cache_key` varchar(64) NOT NULL DEFAULT '',
  `cache_value` text NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `wp_acme_cache`
--

LOCK TABLES `wp_acme_cache` WRITE;
/*!40000 ALTER TABLE `wp_acme_cache` DISABLE KEYS */;

/*!40000 ALTER TABLE `wp_acme_cache` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_acme_log`
--

DROP TABLE IF EXISTS `wp_acme_log`;
CREATE TABLE `wp_acme_log` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `logged_at` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `message` text NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `wp_acme_log`
--

LOCK TABLES `wp_acme_log` WRITE;
/*!40000 ALTER TABLE `wp_acme_log` DISABLE KEYS */;
INSERT INTO `wp_acme_log` VALUES (1,'2026-03-04 05:06:07','Receipt sent to log.reader@acme-log.it, call +1 202-555-0177'),(2,'2026-03-04 05:06:08','Zorblex order shipped');
/*!40000 ALTER TABLE `wp_acme_log` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_acme_notes`
--

DROP TABLE IF EXISTS `wp_acme_notes`;
CREATE TABLE `wp_acme_notes` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `body` text NOT NULL,
  `data` longtext,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `wp_acme_notes`
--

LOCK TABLES `wp_acme_notes` WRITE;
/*!40000 ALTER TABLE `wp_acme_notes` DISABLE KEYS */;
INSERT INTO `wp_acme_notes` VALUES (1,'Thanks for choosing Zorblex! zorblexcorp and zorblex_x stay.',NULL),(2,'MAISON ÉCLAT, Maison Éclat and maison Éclat',NULL),(3,'json','{\"shop\":\"Maison \\u00c9clat\",\"by\":\"ZORBLEX\"}');
/*!40000 ALTER TABLE `wp_acme_notes` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_acme_orders`
--

DROP TABLE IF EXISTS `wp_acme_orders`;
CREATE TABLE `wp_acme_orders` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `customer_name` varchar(100) NOT NULL DEFAULT '',
  `customer_email` varchar(100) NOT NULL DEFAULT '',
  `customer_phone` varchar(30) NOT NULL DEFAULT '',
  `buyer_ip` varchar(45) NOT NULL DEFAULT '',
  `notes` text,
  `shipping` longtext,
  `meta` longtext,
  `created_at` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `wp_acme_orders`
--

LOCK TABLES `wp_acme_orders` WRITE;
/*!40000 ALTER TABLE `wp_acme_orders` DISABLE KEYS */;
INSERT INTO `wp_acme_orders` VALUES (1,{{author - n1 100}},{{email rcnry.buyer1@mail.test 100}},{{phone o1 30 +1 202-555-0151}},{{ip4 i1 45}},{{filler 26 65535}},'a:2:{s:6:\"street\";s:16:\"1 Example Street\";s:5:\"email\";s:{{~n}}:\"{{~email rcnry.buyer1@mail.test}}\";}','{\"buyer\":{\"email\":\"{{~email rcnry.buyer1@mail.test}}\",\"note\":\"gift\"}}','2026-01-02 03:04:05'),(2,{{author - n2 100}},{{email rcnry.buyer2@mail.test 100}},{{phone o2 30 (202) 555-0152}},{{ip6 i2 45}},{{filler 17 65535}},NULL,NULL,'2026-01-03 03:04:05');
/*!40000 ALTER TABLE `wp_acme_orders` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_acme_postmeta`
--

DROP TABLE IF EXISTS `wp_acme_postmeta`;
CREATE TABLE `wp_acme_postmeta` (
  `meta_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `post_id` bigint unsigned NOT NULL DEFAULT '0',
  `meta_key` varchar(255) DEFAULT NULL,
  `meta_value` longtext,
  PRIMARY KEY (`meta_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `wp_acme_postmeta`
--

LOCK TABLES `wp_acme_postmeta` WRITE;
/*!40000 ALTER TABLE `wp_acme_postmeta` DISABLE KEYS */;
INSERT INTO `wp_acme_postmeta` VALUES (1,10,'_wp_old_slug',{{filler 14 4294967295}});
/*!40000 ALTER TABLE `wp_acme_postmeta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_acme_queue`
--

DROP TABLE IF EXISTS `wp_acme_queue`;
CREATE TABLE `wp_acme_queue` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `job` varchar(64) NOT NULL DEFAULT '',
  `payload` text NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `wp_acme_queue`
--

LOCK TABLES `wp_acme_queue` WRITE;
/*!40000 ALTER TABLE `wp_acme_queue` DISABLE KEYS */;
INSERT INTO `wp_acme_queue` VALUES (1,'mail','Mail {{~email scnry.queue@scnry-mail.it}} about job 7');
/*!40000 ALTER TABLE `wp_acme_queue` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_acme_tickets`
--

DROP TABLE IF EXISTS `wp_acme_tickets`;
CREATE TABLE `wp_acme_tickets` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `message` text NOT NULL,
  `support_email` varchar(100) NOT NULL DEFAULT '',
  `note` varchar(100) NOT NULL DEFAULT '',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `wp_acme_tickets`
--

LOCK TABLES `wp_acme_tickets` WRITE;
/*!40000 ALTER TABLE `wp_acme_tickets` DISABLE KEYS */;
INSERT INTO `wp_acme_tickets` VALUES (1,'Write to {{~email help@acme-shop.it}}, or {{~email scnry.buyer@scnry-mail.it}}',{{email help@acme-shop.it 100}},{{known name rcnry_help 100 HELPDESK TEAM}}),(2,'Call {{~phone t1 +1 202-555-0100}} now, not {{~phone t2 +1 202-555-0199}}','','Seen from {{~ip4 t3}} and {{~ip6 t4}}');
/*!40000 ALTER TABLE `wp_acme_tickets` ENABLE KEYS */;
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
  PRIMARY KEY (`option_id`),
  UNIQUE KEY `option_name` (`option_name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `wp_options`
--

LOCK TABLES `wp_options` WRITE;
/*!40000 ALTER TABLE `wp_options` DISABLE KEYS */;
INSERT INTO `wp_options` VALUES (1,'siteurl','https://shop.zorblex.test','on'),(2,'home','https://shop.zorblex.test','on'),(3,'blogname','Zorblex Shop','on'),(5,'admin_email',{{email rcnry.admin@mail.test 4294967295}},'on'),(6,'acme_settings','a:2:{s:7:\"contact\";a:2:{s:5:\"email\";s:{{~n}}:\"{{~email rcnry.settings@mail.test}}\";s:5:\"phone\";s:15:\"{{~phone s1 +1 202-555-0141}}\";}s:4:\"mode\";s:4:\"live\";}','on'),(7,'acme_banner','a:1:{s:4:\"text\";s:26:\"Welcome to Zorblex stores!\";}','on');
/*!40000 ALTER TABLE `wp_options` ENABLE KEYS */;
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

--
-- Dumping data for table `wp_postmeta`
--

LOCK TABLES `wp_postmeta` WRITE;
/*!40000 ALTER TABLE `wp_postmeta` DISABLE KEYS */;
INSERT INTO `wp_postmeta` VALUES (1,10,'_edit_last','1'),(2,10,'_wp_old_slug','kept-old-slug'),(3,10,'_acme_contact',{{email rcnry.contact@mail.test 4294967295}});
/*!40000 ALTER TABLE `wp_postmeta` ENABLE KEYS */;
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
  `acme_phone` varchar(30) NOT NULL DEFAULT '',
  PRIMARY KEY (`ID`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `wp_users`
--

LOCK TABLES `wp_users` WRITE;
/*!40000 ALTER TABLE `wp_users` DISABLE KEYS */;
INSERT INTO `wp_users` VALUES (1,{{login rcnry_admin 60}},{{pass 255}},{{slug rcnry_admin 50}},{{email rcnry.admin@mail.test 100}},{{url 100}},'2020-01-02 03:04:05','reset-pending',0,{{name rcnry_admin 250}},{{phone u1 30 +1 202-555-0131}}),(2,{{login rcnry_help 60}},{{pass 255}},{{slug rcnry_help 50}},{{email help@acme-shop.it 100}},'','2020-01-02 03:04:05','',0,{{name rcnry_help 250}},{{phone u2 30 +1 202-555-0100}});
/*!40000 ALTER TABLE `wp_users` ENABLE KEYS */;
UNLOCK TABLES;

/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2026-12-12 10:00:00
