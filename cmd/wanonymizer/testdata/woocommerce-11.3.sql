-- MySQL dump 10.13  Distrib 8.4.3, for Linux (x86_64)
--
-- Host: localhost    Database: shop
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
-- Table structure for table `wp_actionscheduler_actions`
--

DROP TABLE IF EXISTS `wp_actionscheduler_actions`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_actionscheduler_actions` (
  `action_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `hook` varchar(191) NOT NULL,
  `status` varchar(20) NOT NULL,
  `scheduled_date_gmt` datetime DEFAULT '0000-00-00 00:00:00',
  `scheduled_date_local` datetime DEFAULT '0000-00-00 00:00:00',
  `priority` tinyint unsigned NOT NULL DEFAULT '10',
  `args` varchar(191) DEFAULT NULL,
  `schedule` longtext,
  `group_id` bigint unsigned NOT NULL DEFAULT '0',
  `attempts` int NOT NULL DEFAULT '0',
  `last_attempt_gmt` datetime DEFAULT '0000-00-00 00:00:00',
  `last_attempt_local` datetime DEFAULT '0000-00-00 00:00:00',
  `claim_id` bigint unsigned NOT NULL DEFAULT '0',
  `extended_args` varchar(8000) DEFAULT NULL,
  PRIMARY KEY (`action_id`),
  KEY `hook_status_scheduled_date_gmt` (`hook`(163),`status`,`scheduled_date_gmt`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_actionscheduler_actions`
--

LOCK TABLES `wp_actionscheduler_actions` WRITE;
/*!40000 ALTER TABLE `wp_actionscheduler_actions` DISABLE KEYS */;
INSERT INTO `wp_actionscheduler_actions` VALUES (1,'woocommerce_send_queued_transactional_email','pending','2026-11-01 09:05:00','2026-11-01 09:05:00',10,'[\"woocommerce_new_customer_note\",[{\"order_id\":101,\"customer_note\":\"Rcnry: please ring the bell twice\"}],\"en_US\"]','O:28:\"ActionScheduler_NullSchedule\":0:{}',1,0,'0000-00-00 00:00:00','0000-00-00 00:00:00',0,NULL),(2,'woocommerce_send_queued_transactional_email','pending','2026-11-01 09:05:00','2026-11-01 09:05:00',10,'dbd805e1073d111133293a24654a899b','O:28:\"ActionScheduler_NullSchedule\":0:{}',1,0,'0000-00-00 00:00:00','0000-00-00 00:00:00',0,'[\"woocommerce_created_customer\",[23,{\"first_name\":\"Rcnry-Ada\",\"last_name\":\"Rcnry-Lovelace\",\"source\":\"caf\\u00e9-checkout-block\",\"user_login\":\"rcnry_ada\",\"user_email\":\"rcnry.ada@mail.test\",\"role\":\"customer\"},true],\"en_US\"]'),(3,'woocommerce_deliver_webhook_async','complete','2026-11-01 09:01:00','2026-11-01 09:01:00',10,'{\"webhook_id\":1,\"arg\":101}','O:28:\"ActionScheduler_NullSchedule\":0:{}',1,1,'2026-11-01 09:01:05','2026-11-01 09:01:05',0,NULL);
/*!40000 ALTER TABLE `wp_actionscheduler_actions` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_actionscheduler_claims`
--

DROP TABLE IF EXISTS `wp_actionscheduler_claims`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_actionscheduler_claims` (
  `claim_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `date_created_gmt` datetime DEFAULT '0000-00-00 00:00:00',
  PRIMARY KEY (`claim_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_actionscheduler_claims`
--

LOCK TABLES `wp_actionscheduler_claims` WRITE;
/*!40000 ALTER TABLE `wp_actionscheduler_claims` DISABLE KEYS */;
INSERT INTO `wp_actionscheduler_claims` VALUES (1,'2026-11-01 09:01:00');
/*!40000 ALTER TABLE `wp_actionscheduler_claims` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_actionscheduler_groups`
--

DROP TABLE IF EXISTS `wp_actionscheduler_groups`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_actionscheduler_groups` (
  `group_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `slug` varchar(255) NOT NULL,
  PRIMARY KEY (`group_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_actionscheduler_groups`
--

LOCK TABLES `wp_actionscheduler_groups` WRITE;
/*!40000 ALTER TABLE `wp_actionscheduler_groups` DISABLE KEYS */;
INSERT INTO `wp_actionscheduler_groups` VALUES (1,'woocommerce-emails');
/*!40000 ALTER TABLE `wp_actionscheduler_groups` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_actionscheduler_logs`
--

DROP TABLE IF EXISTS `wp_actionscheduler_logs`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_actionscheduler_logs` (
  `log_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `action_id` bigint unsigned NOT NULL,
  `message` text NOT NULL,
  `log_date_gmt` datetime DEFAULT '0000-00-00 00:00:00',
  `log_date_local` datetime DEFAULT '0000-00-00 00:00:00',
  PRIMARY KEY (`log_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_actionscheduler_logs`
--

LOCK TABLES `wp_actionscheduler_logs` WRITE;
/*!40000 ALTER TABLE `wp_actionscheduler_logs` DISABLE KEYS */;
INSERT INTO `wp_actionscheduler_logs` VALUES (1,1,'action created','2026-11-01 09:00:00','2026-11-01 09:00:00'),(2,3,'action failed via WP Cron: delivery to scnry.fail@scnry-mail.it refused','2026-11-01 09:01:05','2026-11-01 09:01:05');
/*!40000 ALTER TABLE `wp_actionscheduler_logs` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_commentmeta`
--

DROP TABLE IF EXISTS `wp_commentmeta`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_commentmeta` (
  `meta_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `comment_id` bigint unsigned NOT NULL DEFAULT '0',
  `meta_key` varchar(255) DEFAULT NULL,
  `meta_value` longtext,
  PRIMARY KEY (`meta_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_commentmeta`
--

LOCK TABLES `wp_commentmeta` WRITE;
/*!40000 ALTER TABLE `wp_commentmeta` DISABLE KEYS */;
INSERT INTO `wp_commentmeta` VALUES (1,3,'is_customer_note','1'),(2,5,'rating','5'),(3,5,'verified','1');
/*!40000 ALTER TABLE `wp_commentmeta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_comments`
--

DROP TABLE IF EXISTS `wp_comments`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_comments` (
  `comment_ID` bigint unsigned NOT NULL AUTO_INCREMENT,
  `comment_post_ID` bigint unsigned NOT NULL DEFAULT '0',
  `comment_author` tinytext NOT NULL,
  `comment_author_email` varchar(100) NOT NULL DEFAULT '',
  `comment_author_url` varchar(200) NOT NULL DEFAULT '',
  `comment_author_IP` varchar(100) NOT NULL DEFAULT '',
  `comment_date` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `comment_date_gmt` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `comment_content` text NOT NULL,
  `comment_karma` int NOT NULL DEFAULT '0',
  `comment_approved` varchar(20) NOT NULL DEFAULT '1',
  `comment_agent` varchar(255) NOT NULL DEFAULT '',
  `comment_type` varchar(20) NOT NULL DEFAULT 'comment',
  `comment_parent` bigint unsigned NOT NULL DEFAULT '0',
  `user_id` bigint unsigned NOT NULL DEFAULT '0',
  PRIMARY KEY (`comment_ID`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_comments`
--

LOCK TABLES `wp_comments` WRITE;
/*!40000 ALTER TABLE `wp_comments` DISABLE KEYS */;
INSERT INTO `wp_comments` VALUES (1,101,'WooCommerce','woocommerce@scnry-shop.it','','','2026-11-01 09:00:05','2026-11-01 09:00:05','Payment received from scnry.payer@scnry-mail.it (Transaction ID kcnry-txn-101). Order status changed from Pending payment to Processing.',0,'1','WooCommerce','order_note',0,0),(2,102,'WooCommerce','woocommerce@scnry-shop.it','','','2026-11-02 10:00:05','2026-11-02 10:00:05','Order status changed from Processing to Completed.',0,'1','WooCommerce','order_note',0,0),(3,101,'Rcnry Admin Display','rcnry.admin@mail.test','','','2026-11-01 11:00:00','2026-11-01 11:00:00','Rcnry: your parcel left the depot',0,'1','WooCommerce','order_note',0,0),(4,102,'Rcnry Admin Display','rcnry.admin@mail.test','','','2026-11-02 11:00:00','2026-11-02 11:00:00','Rcnry called: deliver to 12 Rcnry Road after six',0,'1','WooCommerce','order_note',0,0),(5,200,'Rcnry Reviewer','rcnry.reviewer@mail.test','','198.51.100.99','2026-11-08 09:00:00','2026-11-08 09:00:00','Rcnry loves this mug, bought two',0,'1','Mozilla/5.0 rcnry-review-ua','review',0,0);
/*!40000 ALTER TABLE `wp_comments` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_options`
--

DROP TABLE IF EXISTS `wp_options`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_options` (
  `option_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `option_name` varchar(191) NOT NULL DEFAULT '',
  `option_value` longtext NOT NULL,
  `autoload` varchar(20) NOT NULL DEFAULT 'yes',
  PRIMARY KEY (`option_id`),
  UNIQUE KEY `option_name` (`option_name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_options`
--

LOCK TABLES `wp_options` WRITE;
/*!40000 ALTER TABLE `wp_options` DISABLE KEYS */;
INSERT INTO `wp_options` VALUES (1,'siteurl','https://kcnry-shop.test','on'),(2,'woocommerce_store_address','12 Rcnry Shop Lane','on'),(3,'woocommerce_store_address_2','Rcnry Unit 4','on'),(4,'woocommerce_store_city','Rcnry-Shopton','on'),(5,'woocommerce_default_country','GB','on'),(6,'woocommerce_store_postcode','CB2 1TN','on'),(7,'woocommerce_tax_based_on','base','on'),(8,'woocommerce_currency','GBP','on'),(9,'woocommerce_email_from_address','rcnry.shop@mail.test','on'),(10,'woocommerce_email_reply_to_address','rcnry.reply@mail.test','on'),(11,'woocommerce_stock_email_recipient','rcnry.stock@mail.test','on'),(12,'woocommerce_new_order_settings','a:6:{s:7:\"enabled\";s:3:\"yes\";s:9:\"recipient\";s:22:\"rcnry.orders@mail.test\";s:2:\"cc\";s:18:\"rcnry.cc@mail.test\";s:3:\"bcc\";s:19:\"rcnry.bcc@mail.test\";s:7:\"subject\";s:0:\"\";s:10:\"email_type\";s:4:\"html\";}','on'),(13,'woocommerce_bacs_accounts','a:1:{i:0;a:6:{s:12:\"account_name\";s:19:\"Rcnry Analytics Ltd\";s:14:\"account_number\";s:14:\"rcnry-12345678\";s:9:\"sort_code\";s:14:\"rcnry-12-34-56\";s:9:\"bank_name\";s:10:\"Kcnry Bank\";s:4:\"iban\";s:22:\"GB33RCNRY0000012345678\";s:3:\"bic\";s:9:\"RCNRYGB2L\";}}','on'),(14,'woocommerce_paypal_settings','a:11:{s:7:\"enabled\";s:3:\"yes\";s:5:\"email\";s:22:\"rcnry.paypal@mail.test\";s:14:\"receiver_email\";s:24:\"rcnry.receiver@mail.test\";s:14:\"identity_token\";s:20:\"rcnry-identity-token\";s:12:\"api_username\";s:14:\"rcnry-api-user\";s:12:\"api_password\";s:18:\"rcnry-api-password\";s:13:\"api_signature\";s:19:\"rcnry-api-signature\";s:20:\"sandbox_api_username\";s:18:\"rcnry-sandbox-user\";s:20:\"sandbox_api_password\";s:22:\"rcnry-sandbox-password\";s:21:\"sandbox_api_signature\";s:23:\"rcnry-sandbox-signature\";s:9:\"image_url\";s:32:\"https://kcnry-shop.test/logo.png\";}','on'),(15,'woocommerce_share_key','rcnry-share-key-0001','on'),(16,'woocommerce_helper_data','a:2:{s:4:\"auth\";a:5:{s:12:\"access_token\";s:19:\"rcnry-helper-access\";s:19:\"access_token_secret\";s:19:\"rcnry-helper-secret\";s:7:\"site_id\";i:4242;s:7:\"user_id\";i:1;s:7:\"updated\";i:1700000000;}s:14:\"auth_user_data\";a:1:{s:5:\"email\";s:22:\"rcnry.helper@mail.test\";}}','off'),(17,'woocommerce_maxmind_geolocation_settings','a:2:{s:11:\"license_key\";s:21:\"rcnry-maxmind-license\";s:13:\"database_path\";s:32:\"/var/kcnry/GeoLite2-Country.mmdb\";}','on'),(18,'woocommerce_calc_taxes','yes','on');
/*!40000 ALTER TABLE `wp_options` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_postmeta`
--

DROP TABLE IF EXISTS `wp_postmeta`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_postmeta` (
  `meta_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `post_id` bigint unsigned NOT NULL DEFAULT '0',
  `meta_key` varchar(255) DEFAULT NULL,
  `meta_value` longtext,
  PRIMARY KEY (`meta_id`),
  KEY `post_id` (`post_id`),
  KEY `meta_key` (`meta_key`(191))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_postmeta`
--

LOCK TABLES `wp_postmeta` WRITE;
/*!40000 ALTER TABLE `wp_postmeta` DISABLE KEYS */;
INSERT INTO `wp_postmeta` VALUES (1001,101,'_order_key','wc_order_kcnry101key'),(1002,101,'_customer_user','23'),(1003,101,'_payment_method','bacs'),(1004,101,'_order_currency','GBP'),(1005,101,'_order_total','29.00'),(1006,101,'_order_tax','5.00'),(1007,101,'_transaction_id','kcnry-txn-101'),(1008,101,'_date_paid','1762000000'),(1009,101,'_cart_hash','kcnry0cart0hash0101'),(1010,101,'_customer_ip_address','192.0.2.10'),(1011,101,'_customer_user_agent','Mozilla/5.0 rcnry-ua-101'),(1012,101,'_billing_first_name','Rcnry-Ada'),(1013,101,'_billing_last_name','Rcnry-Lovelace'),(1014,101,'_billing_company','Rcnry Analytics Ltd'),(1015,101,'_billing_address_1','12 Rcnry Road'),(1016,101,'_billing_address_2','Flat Rcnry 3'),(1017,101,'_billing_city','Rcnry-Cambridge'),(1018,101,'_billing_state',''),(1019,101,'_billing_postcode','CB1 2AB'),(1020,101,'_billing_country','GB'),(1021,101,'_billing_email','rcnry.ada@mail.test'),(1022,101,'_billing_phone','+1 201-555-0142'),(1023,101,'_shipping_first_name','Rcnry-Ada'),(1024,101,'_shipping_last_name','Rcnry-Lovelace'),(1025,101,'_shipping_company',''),(1026,101,'_shipping_address_1','7 Rcnry Gracht'),(1027,101,'_shipping_address_2',''),(1028,101,'_shipping_city','Amsterdam'),(1029,101,'_shipping_state',''),(1030,101,'_shipping_postcode','1012 AB'),(1031,101,'_shipping_country','NL'),(1032,101,'_shipping_phone','+1 416-555-0175'),(1033,101,'_billing_address_index','Rcnry-Ada Rcnry-Lovelace Rcnry Analytics Ltd 12 Rcnry Road Flat Rcnry 3 Rcnry-Cambridge CB1 2AB GB rcnry.ada@mail.test +1 201-555-0142'),(1034,101,'_shipping_address_index','Rcnry-Ada Rcnry-Lovelace 7 Rcnry Gracht Amsterdam 1012 AB NL +1 416-555-0175'),(1035,101,'_wc_order_attribution_source_type','organic'),(1036,101,'_wc_order_attribution_referrer','https://kcnry-search.test/'),(1037,101,'_wc_order_attribution_user_agent','Mozilla/5.0 rcnry-attribution-101'),(1038,101,'_billing_invoice_email','scnry.invoice@scnry-mail.it'),(1039,101,'_wc_other/kcnry-gifts/gift-message','Please wrap it, thanks to scnry.gift@scnry-mail.it'),(1040,102,'_order_key','wc_order_kcnry102key'),(1041,102,'_customer_user','23'),(1042,102,'_payment_method','bacs'),(1043,102,'_order_currency','GBP'),(1044,102,'_order_total','45.00'),(1045,102,'_order_tax','3.26'),(1046,102,'_transaction_id','kcnry-txn-102'),(1047,102,'_date_paid','1762000000'),(1048,102,'_cart_hash','kcnry0cart0hash0102'),(1049,102,'_customer_ip_address','192.0.2.10'),(1050,102,'_customer_user_agent','Mozilla/5.0 rcnry-ua-102'),(1051,102,'_billing_first_name','Rcnry-Ada'),(1052,102,'_billing_last_name','Rcnry-Lovelace'),(1053,102,'_billing_company',''),(1054,102,'_billing_address_1','12 Rcnry Road'),(1055,102,'_billing_address_2',''),(1056,102,'_billing_city','Rcnry-Cambridge'),(1057,102,'_billing_state',''),(1058,102,'_billing_postcode','cb1 2ab'),(1059,102,'_billing_country','GB'),(1060,102,'_billing_email','rcnry.ada@mail.test'),(1061,102,'_billing_phone','+1 201-555-0142'),(1062,102,'_shipping_first_name','Rcnry-Giftfirst'),(1063,102,'_shipping_last_name','Rcnry-Giftlast'),(1064,102,'_shipping_company','Rcnry Gifts Inc'),(1065,102,'_shipping_address_1','500 Rcnry Boulevard'),(1066,102,'_shipping_address_2','Suite Rcnry 9'),(1067,102,'_shipping_city','Los Angeles'),(1068,102,'_shipping_state','CA'),(1069,102,'_shipping_postcode','90012-3456'),(1070,102,'_shipping_country','US'),(1071,102,'_shipping_phone','(310) 555-0164'),(1072,102,'_billing_address_index','Rcnry-Ada Rcnry-Lovelace 12 Rcnry Road Rcnry-Cambridge cb1 2ab GB rcnry.ada@mail.test +1 201-555-0142'),(1073,102,'_shipping_address_index','Rcnry-Giftfirst Rcnry-Giftlast Rcnry Gifts Inc 500 Rcnry Boulevard Suite Rcnry 9 Los Angeles CA 90012-3456 US (310) 555-0164'),(1074,102,'_wc_order_attribution_source_type','organic'),(1075,102,'_wc_order_attribution_referrer','https://kcnry-search.test/'),(1076,102,'_wc_order_attribution_user_agent','Mozilla/5.0 rcnry-attribution-102'),(1077,103,'_order_key','wc_order_kcnry103key'),(1078,103,'_customer_user','23'),(1079,103,'_payment_method','cheque'),(1080,103,'_order_currency','GBP'),(1081,103,'_order_total','11.30'),(1082,103,'_order_tax','1.30'),(1083,103,'_transaction_id',''),(1084,103,'_date_paid','1762000000'),(1085,103,'_cart_hash','kcnry0cart0hash0103'),(1086,103,'_customer_ip_address','192.0.2.10'),(1087,103,'_customer_user_agent','Mozilla/5.0 rcnry-ua-103'),(1088,103,'_billing_first_name','Rcnry-Augusta'),(1089,103,'_billing_last_name','Rcnry-King'),(1090,103,'_billing_company',''),(1091,103,'_billing_address_1','24 Rcnry Street'),(1092,103,'_billing_address_2',''),(1093,103,'_billing_city','Rcnry-Ottawa'),(1094,103,'_billing_state','ON'),(1095,103,'_billing_postcode','K1A 0B1'),(1096,103,'_billing_country','CA'),(1097,103,'_billing_email','rcnry.augusta@mail.test'),(1098,103,'_billing_phone','+1 613-555-0133'),(1099,103,'_shipping_first_name',''),(1100,103,'_shipping_last_name',''),(1101,103,'_shipping_company',''),(1102,103,'_shipping_address_1',''),(1103,103,'_shipping_address_2',''),(1104,103,'_shipping_city',''),(1105,103,'_shipping_state',''),(1106,103,'_shipping_postcode',''),(1107,103,'_shipping_country',''),(1108,103,'_shipping_phone',''),(1109,103,'_billing_address_index','Rcnry-Augusta Rcnry-King 24 Rcnry Street Rcnry-Ottawa ON K1A 0B1 CA rcnry.augusta@mail.test +1 613-555-0133'),(1110,103,'_shipping_address_index',''),(1111,103,'_wc_order_attribution_source_type','organic'),(1112,103,'_wc_order_attribution_referrer','https://kcnry-search.test/'),(1113,103,'_wc_order_attribution_user_agent','Mozilla/5.0 rcnry-attribution-103'),(1114,104,'_order_key','wc_order_kcnry104key'),(1115,104,'_customer_user','0'),(1116,104,'_payment_method','bacs'),(1117,104,'_order_currency','GBP'),(1118,104,'_order_total','24.60'),(1119,104,'_order_tax','4.60'),(1120,104,'_transaction_id','kcnry-txn-104'),(1121,104,'_date_paid','1762000000'),(1122,104,'_cart_hash','kcnry0cart0hash0104'),(1123,104,'_customer_ip_address','192.0.2.20'),(1124,104,'_customer_user_agent','Mozilla/5.0 rcnry-ua-104'),(1125,104,'_billing_first_name','Rcnry-Guestfirst'),(1126,104,'_billing_last_name','Rcnry-Guestlast'),(1127,104,'_billing_company','Rcnry Guest Co'),(1128,104,'_billing_address_1','3 Rcnry Quay'),(1129,104,'_billing_address_2',''),(1130,104,'_billing_city','Rcnry-Dublin'),(1131,104,'_billing_state','D'),(1132,104,'_billing_postcode','D02 X285'),(1133,104,'_billing_country','IE'),(1134,104,'_billing_email','rcnry.guest@mail.test'),(1135,104,'_billing_phone','+1 202-555-0110'),(1136,104,'_shipping_first_name','Rcnry-Guestfirst'),(1137,104,'_shipping_last_name','Rcnry-Guestlast'),(1138,104,'_shipping_company',''),(1139,104,'_shipping_address_1','9 Rcnry Strasse'),(1140,104,'_shipping_address_2',''),(1141,104,'_shipping_city','Rcnry-Berlin'),(1142,104,'_shipping_state',''),(1143,104,'_shipping_postcode','10117'),(1144,104,'_shipping_country','DE'),(1145,104,'_shipping_phone',''),(1146,104,'_billing_address_index','Rcnry-Guestfirst Rcnry-Guestlast Rcnry Guest Co 3 Rcnry Quay Rcnry-Dublin D D02 X285 IE rcnry.guest@mail.test +1 202-555-0110'),(1147,104,'_shipping_address_index','Rcnry-Guestfirst Rcnry-Guestlast 9 Rcnry Strasse Rcnry-Berlin 10117 DE'),(1148,104,'_wc_order_attribution_source_type','organic'),(1149,104,'_wc_order_attribution_referrer','https://kcnry-search.test/'),(1150,104,'_wc_order_attribution_user_agent','Mozilla/5.0 rcnry-attribution-104'),(1151,106,'_order_key','wc_order_kcnry106key'),(1152,106,'_customer_user','24'),(1153,106,'_payment_method','paypal'),(1154,106,'_order_currency','GBP'),(1155,106,'_order_total','23.80'),(1156,106,'_order_tax','3.80'),(1157,106,'_transaction_id','kcnry-txn-106'),(1158,106,'_date_paid','1762000000'),(1159,106,'_cart_hash','kcnry0cart0hash0106'),(1160,106,'_customer_ip_address','198.51.100.7'),(1161,106,'_customer_user_agent','Mozilla/5.0 rcnry-ua-106'),(1162,106,'_billing_first_name','Rcnry-Bob'),(1163,106,'_billing_last_name','Rcnry-Builder'),(1164,106,'_billing_company',''),(1165,106,'_billing_address_1','1 Rcnry Platz'),(1166,106,'_billing_address_2',''),(1167,106,'_billing_city','Rcnry-Munich'),(1168,106,'_billing_state',''),(1169,106,'_billing_postcode','80331'),(1170,106,'_billing_country','DE'),(1171,106,'_billing_email','rcnry.bob@mail.test'),(1172,106,'_billing_phone','+1 312-555-0190'),(1173,106,'_shipping_first_name','Rcnry-Bob'),(1174,106,'_shipping_last_name','Rcnry-Builder'),(1175,106,'_shipping_company',''),(1176,106,'_shipping_address_1','4 Rcnry Ring Road'),(1177,106,'_shipping_address_2',''),(1178,106,'_shipping_city','Rcnry-Accra'),(1179,106,'_shipping_state',''),(1180,106,'_shipping_postcode','GA-183-8164'),(1181,106,'_shipping_country','GH'),(1182,106,'_shipping_phone',''),(1183,106,'_billing_address_index','Rcnry-Bob Rcnry-Builder 1 Rcnry Platz Rcnry-Munich 80331 DE rcnry.bob@mail.test +1 312-555-0190'),(1184,106,'_shipping_address_index','Rcnry-Bob Rcnry-Builder 4 Rcnry Ring Road Rcnry-Accra GA-183-8164 GH'),(1185,106,'_wc_order_attribution_source_type','organic'),(1186,106,'_wc_order_attribution_referrer','https://kcnry-search.test/'),(1187,106,'_wc_order_attribution_user_agent','Mozilla/5.0 rcnry-attribution-106'),(1188,106,'Payer first name','Rcnry-Bob'),(1189,106,'Payer last name','Rcnry-Builder'),(1190,106,'Payer PayPal address','rcnry.bob@mail.test'),(1191,106,'Transaction ID','kcnry-txn-106'),(1192,106,'Payment type','instant'),(1193,106,'_paypal_capture_id','kcnry-capture-106'),(1194,106,'_paypal_order_id','kcnry-paypal-order-106'),(1195,107,'_order_key','wc_order_kcnry107key'),(1196,107,'_customer_user','0'),(1197,107,'_payment_method','cod'),(1198,107,'_order_currency','GBP'),(1199,107,'_order_total','20.00'),(1200,107,'_order_tax','0.00'),(1201,107,'_transaction_id',''),(1202,107,'_date_paid','1762000000'),(1203,107,'_cart_hash','kcnry0cart0hash0107'),(1204,107,'_customer_ip_address','2001:db8:cafe::17'),(1205,107,'_customer_user_agent','Mozilla/5.0 rcnry-ua-107'),(1206,107,'_billing_first_name','Rcnry-Nyfirst'),(1207,107,'_billing_last_name','Rcnry-Nylast'),(1208,107,'_billing_company',''),(1209,107,'_billing_address_1','350 Rcnry Avenue'),(1210,107,'_billing_address_2',''),(1211,107,'_billing_city','Rcnry-New York'),(1212,107,'_billing_state','NY'),(1213,107,'_billing_postcode','10001'),(1214,107,'_billing_country','US'),(1215,107,'_billing_email','rcnry.ny@mail.test'),(1216,107,'_billing_phone','(212) 555-0187'),(1217,107,'_shipping_first_name','Rcnry-Nyfirst'),(1218,107,'_shipping_last_name','Rcnry-Nylast'),(1219,107,'_shipping_company',''),(1220,107,'_shipping_address_1','2 Rcnry Lane'),(1221,107,'_shipping_address_2',''),(1222,107,'_shipping_city','Rcnry-Galway'),(1223,107,'_shipping_state','G'),(1224,107,'_shipping_postcode','H91 E2K3'),(1225,107,'_shipping_country','IE'),(1226,107,'_shipping_phone',''),(1227,107,'_billing_address_index','Rcnry-Nyfirst Rcnry-Nylast 350 Rcnry Avenue Rcnry-New York NY 10001 US rcnry.ny@mail.test (212) 555-0187'),(1228,107,'_shipping_address_index','Rcnry-Nyfirst Rcnry-Nylast 2 Rcnry Lane Rcnry-Galway G H91 E2K3 IE'),(1229,107,'_wc_order_attribution_source_type','organic'),(1230,107,'_wc_order_attribution_referrer','https://kcnry-search.test/'),(1231,107,'_wc_order_attribution_user_agent','Mozilla/5.0 rcnry-attribution-107'),(1232,105,'_order_key','wc_order_kcnry105key'),(1233,105,'_order_currency','GBP'),(1234,105,'_order_total','-10.00'),(1235,105,'_refund_amount','10.00'),(1236,105,'_refund_reason','Rcnry broke the handle, refund half'),(1237,105,'_refunded_by','1'),(1238,105,'_refunded_payment',''),(1239,300,'discount_type','percent'),(1240,300,'coupon_amount','10'),(1241,300,'customer_email','a:1:{i:0;s:19:\"rcnry.vip@mail.test\";}'),(1242,300,'usage_count','2'),(1243,300,'_used_by','23'),(1244,300,'_used_by','rcnry.guest@mail.test'),(1245,300,'_used_by_email','23:rcnry.ada@mail.test'),(1246,200,'_price','10.00'),(1247,200,'_sku','KCNRY-MUG'),(1248,200,'_downloadable','yes');
/*!40000 ALTER TABLE `wp_postmeta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_posts`
--

DROP TABLE IF EXISTS `wp_posts`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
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
  PRIMARY KEY (`ID`),
  KEY `type_status_date` (`post_type`,`post_status`,`post_date`,`ID`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_posts`
--

LOCK TABLES `wp_posts` WRITE;
/*!40000 ALTER TABLE `wp_posts` DISABLE KEYS */;
INSERT INTO `wp_posts` VALUES (101,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','','Order &ndash; 2026-11-01','Rcnry: leave the parcel at the back door','wc-processing','closed','closed','wc_order_kcnry101key','order-2026-11-01','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-shop.test/?post_type=shop_order&p=101',0,'shop_order','',2),(102,1,'2026-11-02 10:00:00','2026-11-02 10:00:00','','Order &ndash; 2026-11-02','Rcnry: it is a gift, no invoice in the box','wc-completed','closed','closed','wc_order_kcnry102key','order-2026-11-02','','','2026-11-02 10:00:00','2026-11-02 10:00:00','',0,'https://kcnry-shop.test/?post_type=shop_order&p=102',0,'shop_order','',2),(103,1,'2026-11-03 11:00:00','2026-11-03 11:00:00','','Order &ndash; 2026-11-03','','wc-on-hold','closed','closed','wc_order_kcnry103key','order-2026-11-03','','','2026-11-03 11:00:00','2026-11-03 11:00:00','',0,'https://kcnry-shop.test/?post_type=shop_order&p=103',0,'shop_order','',0),(104,1,'2026-11-04 12:00:00','2026-11-04 12:00:00','','Order &ndash; 2026-11-04','Rcnry: call before delivery','wc-processing','closed','closed','wc_order_kcnry104key','order-2026-11-04','','','2026-11-04 12:00:00','2026-11-04 12:00:00','',0,'https://kcnry-shop.test/?post_type=shop_order&p=104',0,'shop_order','',0),(105,1,'2026-11-05 13:00:00','2026-11-05 13:00:00','','Refund &ndash; 2026-11-05','','wc-completed','closed','closed','wc_order_kcnry105key','refund-2026-11-05','','','2026-11-05 13:00:00','2026-11-05 13:00:00','',101,'https://kcnry-shop.test/?post_type=shop_order_refund&p=105',0,'shop_order_refund','',0),(106,1,'2026-11-06 14:00:00','2026-11-06 14:00:00','','Order &ndash; 2026-11-06','','wc-completed','closed','closed','wc_order_kcnry106key','order-2026-11-06','','','2026-11-06 14:00:00','2026-11-06 14:00:00','',0,'https://kcnry-shop.test/?post_type=shop_order&p=106',0,'shop_order','',0),(107,1,'2026-11-07 15:00:00','2026-11-07 15:00:00','','Order &ndash; 2026-11-07','','wc-pending','closed','closed','wc_order_kcnry107key','order-2026-11-07','','','2026-11-07 15:00:00','2026-11-07 15:00:00','',0,'https://kcnry-shop.test/?post_type=shop_order&p=107',0,'shop_order','',0),(200,1,'2026-10-01 09:00:00','2026-10-01 09:00:00','A mug for kcnry tea.','Kcnry Mug','','publish','closed','closed','','kcnry-mug','','','2026-10-01 09:00:00','2026-10-01 09:00:00','',0,'https://kcnry-shop.test/?post_type=product&p=200',0,'product','',1),(300,1,'2026-10-02 09:00:00','2026-10-02 09:00:00','','kcnry10','Ten percent off','publish','closed','closed','','kcnry10','','','2026-10-02 09:00:00','2026-10-02 09:00:00','',0,'https://kcnry-shop.test/?post_type=shop_coupon&p=300',0,'shop_coupon','',0);
/*!40000 ALTER TABLE `wp_posts` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_usermeta`
--

DROP TABLE IF EXISTS `wp_usermeta`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_usermeta` (
  `umeta_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL DEFAULT '0',
  `meta_key` varchar(255) DEFAULT NULL,
  `meta_value` longtext,
  PRIMARY KEY (`umeta_id`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_usermeta`
--

LOCK TABLES `wp_usermeta` WRITE;
/*!40000 ALTER TABLE `wp_usermeta` DISABLE KEYS */;
INSERT INTO `wp_usermeta` VALUES (3001,1,'nickname','rcnry_admin'),(3002,1,'first_name','Rcnry-Admin'),(3003,1,'last_name','Rcnry-Boss'),(3004,1,'wp_capabilities','a:1:{s:13:\"administrator\";b:1;}'),(3005,23,'nickname','rcnry_ada'),(3006,23,'first_name','Rcnry-Ada'),(3007,23,'last_name','Rcnry-Lovelace'),(3008,23,'wp_capabilities','a:1:{s:8:\"customer\";b:1;}'),(3009,23,'_wc_email_verified_wp','rcnry.ada@mail.test'),(3010,23,'_wc_email_verification_key_wp','1700000000:$wp$rcnry-verify-ada'),(3011,23,'wc_last_active','1764460800'),(3012,23,'paying_customer','1'),(3013,23,'last_update','1764460800'),(3023,23,'billing_first_name','Rcnry-Ada'),(3024,23,'billing_last_name','Rcnry-Lovelace'),(3025,23,'billing_company','Rcnry Analytics Ltd'),(3026,23,'billing_address_1','12 Rcnry Road'),(3027,23,'billing_address_2','Flat Rcnry 3'),(3028,23,'billing_city','Rcnry-Cambridge'),(3029,23,'billing_postcode','CB1 2AB'),(3030,23,'billing_country','GB'),(3031,23,'billing_state',''),(3032,23,'billing_email','rcnry.ada@mail.test'),(3033,23,'billing_phone','+1 201-555-0142'),(3034,23,'shipping_first_name','Rcnry-Ada'),(3035,23,'shipping_last_name','Rcnry-Lovelace'),(3036,23,'shipping_company',''),(3037,23,'shipping_address_1','7 Rcnry Gracht'),(3038,23,'shipping_address_2',''),(3039,23,'shipping_city','Amsterdam'),(3040,23,'shipping_postcode','1012 AB'),(3041,23,'shipping_country','NL'),(3042,23,'shipping_state',''),(3043,23,'shipping_phone','+1 416-555-0175'),(3044,23,'_woocommerce_persistent_cart_1','a:1:{s:4:\"cart\";a:1:{s:32:\"c4ca4238a0b923820dcc509a6f75849b\";a:11:{s:3:\"key\";s:32:\"c4ca4238a0b923820dcc509a6f75849b\";s:10:\"product_id\";i:200;s:12:\"variation_id\";i:0;s:9:\"variation\";a:1:{s:13:\"attribute_fit\";s:23:\"Men\'s \"slim\" fit \\ tall\";}s:8:\"quantity\";i:2;s:9:\"data_hash\";s:32:\"b5c1d5ca8bae6d4896cf1807cdf763f0\";s:13:\"line_tax_data\";a:2:{s:8:\"subtotal\";a:1:{i:1;s:1:\"4\";}s:5:\"total\";a:1:{i:1;s:1:\"4\";}}s:13:\"line_subtotal\";s:2:\"20\";s:17:\"line_subtotal_tax\";s:1:\"4\";s:10:\"line_total\";s:2:\"20\";s:8:\"line_tax\";s:1:\"4\";}}}'),(3014,24,'nickname','rcnry_bob'),(3015,24,'first_name','Rcnry-Bob'),(3016,24,'last_name','Rcnry-Builder'),(3017,24,'wp_capabilities','a:1:{s:8:\"customer\";b:1;}'),(3018,24,'_wc_email_verified_wp','rcnry.bob@mail.test'),(3019,24,'_wc_email_verification_key_wp','1700000000:$wp$rcnry-verify-bob'),(3020,24,'wc_last_active','1764460800'),(3021,24,'paying_customer','1'),(3022,24,'last_update','1764460800'),(3045,24,'billing_first_name','Rcnry-Bob'),(3046,24,'billing_last_name','Rcnry-Builder'),(3047,24,'billing_company',''),(3048,24,'billing_address_1','1 Rcnry Platz'),(3049,24,'billing_address_2',''),(3050,24,'billing_city','Rcnry-Munich'),(3051,24,'billing_postcode','80331'),(3052,24,'billing_country','DE'),(3053,24,'billing_state',''),(3054,24,'billing_email','rcnry.bob@mail.test'),(3055,24,'billing_phone','+1 312-555-0190'),(3056,24,'shipping_first_name','Rcnry-Bob'),(3057,24,'shipping_last_name','Rcnry-Builder'),(3058,24,'shipping_company',''),(3059,24,'shipping_address_1','4 Rcnry Ring Road'),(3060,24,'shipping_address_2',''),(3061,24,'shipping_city','Rcnry-Accra'),(3062,24,'shipping_postcode','GA-183-8164'),(3063,24,'shipping_country','GH'),(3064,24,'shipping_state',''),(3065,24,'shipping_phone','');
/*!40000 ALTER TABLE `wp_usermeta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_users`
--

DROP TABLE IF EXISTS `wp_users`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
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
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_users`
--

LOCK TABLES `wp_users` WRITE;
/*!40000 ALTER TABLE `wp_users` DISABLE KEYS */;
INSERT INTO `wp_users` VALUES (1,'rcnry_admin','$P$Brcnry-admin.pass','rcnry-admin','rcnry.admin@mail.test','https://rcnry-admin.test','2020-01-02 03:04:05','',0,'Rcnry Admin Display'),(23,'rcnry_ada','$P$Brcnry-ada.pass','rcnry-ada','rcnry.ada@mail.test','','2026-10-15 08:00:00','1700000023:$P$Brcnry.key',0,'Rcnry Ada Display'),(24,'rcnry_bob','$P$Brcnry-bob.pass','rcnry-bob','rcnry.bob@mail.test','','2026-10-16 08:00:00','',0,'Rcnry Bob Display');
/*!40000 ALTER TABLE `wp_users` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_admin_note_actions`
--

DROP TABLE IF EXISTS `wp_wc_admin_note_actions`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_admin_note_actions` (
  `action_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `note_id` bigint unsigned NOT NULL,
  `name` varchar(255) NOT NULL,
  `label` varchar(255) NOT NULL,
  `query` longtext NOT NULL,
  `status` varchar(255) NOT NULL,
  `actioned_text` varchar(255) NOT NULL,
  `nonce_action` varchar(255) NULL DEFAULT NULL,
  `nonce_name` varchar(255) NULL DEFAULT NULL,
  PRIMARY KEY (`action_id`),
  KEY `note_id` (`note_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_admin_note_actions`
--

LOCK TABLES `wp_wc_admin_note_actions` WRITE;
/*!40000 ALTER TABLE `wp_wc_admin_note_actions` DISABLE KEYS */;
INSERT INTO `wp_wc_admin_note_actions` VALUES (1,1,'learn-more','Learn more','https://kcnry-docs.test/','actioned','',NULL,NULL);
/*!40000 ALTER TABLE `wp_wc_admin_note_actions` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_admin_notes`
--

DROP TABLE IF EXISTS `wp_wc_admin_notes`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_admin_notes` (
  `note_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(255) NOT NULL,
  `type` varchar(20) NOT NULL,
  `locale` varchar(20) NOT NULL,
  `title` longtext NOT NULL,
  `content` longtext NOT NULL,
  `content_data` longtext NULL,
  `status` varchar(200) NOT NULL,
  `source` varchar(200) NOT NULL,
  `date_created` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `date_reminder` datetime NULL DEFAULT NULL,
  `is_snoozable` tinyint(1) DEFAULT 0 NOT NULL,
  `layout` varchar(20) DEFAULT '' NOT NULL,
  `image` varchar(200) NULL DEFAULT NULL,
  `is_deleted` tinyint(1) DEFAULT 0 NOT NULL,
  `is_read` tinyint(1) DEFAULT 0 NOT NULL,
  `icon` varchar(200) NOT NULL default 'info',
  PRIMARY KEY (`note_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_admin_notes`
--

LOCK TABLES `wp_wc_admin_notes` WRITE;
/*!40000 ALTER TABLE `wp_wc_admin_notes` DISABLE KEYS */;
INSERT INTO `wp_wc_admin_notes` VALUES (1,'wc-admin-kcnry-welcome','info','en_US','Kcnry welcome','Welcome to the kcnry shop.','{}','unactioned','woocommerce-admin','2026-10-01 09:00:00',NULL,0,'plain',NULL,0,0,'info');
/*!40000 ALTER TABLE `wp_wc_admin_notes` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_category_lookup`
--

DROP TABLE IF EXISTS `wp_wc_category_lookup`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_category_lookup` (
  `category_tree_id` bigint unsigned NOT NULL,
  `category_id` bigint unsigned NOT NULL,
  PRIMARY KEY (`category_tree_id`,`category_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_category_lookup`
--

LOCK TABLES `wp_wc_category_lookup` WRITE;
/*!40000 ALTER TABLE `wp_wc_category_lookup` DISABLE KEYS */;
INSERT INTO `wp_wc_category_lookup` VALUES (15,15);
/*!40000 ALTER TABLE `wp_wc_category_lookup` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_customer_lookup`
--

DROP TABLE IF EXISTS `wp_wc_customer_lookup`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_customer_lookup` (
  `customer_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned DEFAULT NULL,
  `username` varchar(60) DEFAULT '' NOT NULL,
  `first_name` varchar(255) NOT NULL,
  `last_name` varchar(255) NOT NULL,
  `email` varchar(100) NULL default NULL,
  `date_last_active` timestamp NULL default null,
  `date_registered` timestamp NULL default null,
  `country` char(2) DEFAULT '' NOT NULL,
  `postcode` varchar(20) DEFAULT '' NOT NULL,
  `city` varchar(100) DEFAULT '' NOT NULL,
  `state` varchar(100) DEFAULT '' NOT NULL,
  `billing_phone` varchar(100) DEFAULT '' NOT NULL,
  `shipping_phone` varchar(100) DEFAULT '' NOT NULL,
  PRIMARY KEY (`customer_id`),
  UNIQUE KEY `user_id` (`user_id`),
  KEY `email` (`email`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_customer_lookup`
--

LOCK TABLES `wp_wc_customer_lookup` WRITE;
/*!40000 ALTER TABLE `wp_wc_customer_lookup` DISABLE KEYS */;
INSERT INTO `wp_wc_customer_lookup` VALUES (1,23,'rcnry_ada','Rcnry-Ada','Rcnry-Lovelace','rcnry.ada@mail.test','2026-11-30 00:00:00','2026-10-15 08:00:00','GB','CB1 2AB','Rcnry-Cambridge','','+1 201-555-0142','+1 416-555-0175'),(2,24,'rcnry_bob','Rcnry-Bob','Rcnry-Builder','rcnry.bob@mail.test','2026-11-30 00:00:00','2026-10-16 08:00:00','DE','80331','Rcnry-Munich','','+1 312-555-0190',''),(3,NULL,'','Rcnry-Guestfirst','Rcnry-Guestlast','rcnry.guest@mail.test','2026-11-30 00:00:00',NULL,'IE','D02 X285','Rcnry-Dublin','D','+1 202-555-0110',''),(4,NULL,'','Rcnry-Nyfirst','Rcnry-Nylast','rcnry.ny@mail.test','2026-11-30 00:00:00',NULL,'US','10001','Rcnry-New York','NY','(212) 555-0187','');
/*!40000 ALTER TABLE `wp_wc_customer_lookup` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_download_log`
--

DROP TABLE IF EXISTS `wp_wc_download_log`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_download_log` (
  `download_log_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `timestamp` datetime NOT NULL,
  `permission_id` bigint unsigned NOT NULL,
  `user_id` bigint unsigned NULL,
  `user_ip_address` varchar(100) NULL DEFAULT '',
  PRIMARY KEY (`download_log_id`),
  KEY `permission_id` (`permission_id`),
  KEY `timestamp` (`timestamp`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_download_log`
--

LOCK TABLES `wp_wc_download_log` WRITE;
/*!40000 ALTER TABLE `wp_wc_download_log` DISABLE KEYS */;
INSERT INTO `wp_wc_download_log` VALUES (1,'2026-11-01 12:00:00',1,23,'192.0.2.10'),(2,'2026-11-04 13:00:00',2,NULL,'203.0.113.5');
/*!40000 ALTER TABLE `wp_wc_download_log` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_order_addresses`
--

DROP TABLE IF EXISTS `wp_wc_order_addresses`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_order_addresses` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `order_id` bigint unsigned NOT NULL,
  `address_type` varchar(20) NULL,
  `first_name` text NULL,
  `last_name` text NULL,
  `company` text NULL,
  `address_1` text NULL,
  `address_2` text NULL,
  `city` text NULL,
  `state` text NULL,
  `postcode` text NULL,
  `country` text NULL,
  `email` varchar(320) NULL,
  `phone` varchar(100) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `address_type_order_id` (`address_type`,`order_id`),
  KEY `email` (`email`(191))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_order_addresses`
--

LOCK TABLES `wp_wc_order_addresses` WRITE;
/*!40000 ALTER TABLE `wp_wc_order_addresses` DISABLE KEYS */;
INSERT INTO `wp_wc_order_addresses` VALUES (1,101,'billing','Rcnry-Ada','Rcnry-Lovelace','Rcnry Analytics Ltd','12 Rcnry Road','Flat Rcnry 3','Rcnry-Cambridge','','CB1 2AB','GB','rcnry.ada@mail.test','+1 201-555-0142'),(2,101,'shipping','Rcnry-Ada','Rcnry-Lovelace','','7 Rcnry Gracht','','Amsterdam','','1012 AB','NL',NULL,'+1 416-555-0175'),(3,102,'billing','Rcnry-Ada','Rcnry-Lovelace','','12 Rcnry Road','','Rcnry-Cambridge','','cb1 2ab','GB','rcnry.ada@mail.test','+1 201-555-0142'),(4,102,'shipping','Rcnry-Giftfirst','Rcnry-Giftlast','Rcnry Gifts Inc','500 Rcnry Boulevard','Suite Rcnry 9','Los Angeles','CA','90012-3456','US',NULL,'(310) 555-0164'),(5,103,'billing','Rcnry-Augusta','Rcnry-King','','24 Rcnry Street','','Rcnry-Ottawa','ON','K1A 0B1','CA','rcnry.augusta@mail.test','+1 613-555-0133'),(6,103,'shipping','','','','','','','','','',NULL,''),(7,104,'billing','Rcnry-Guestfirst','Rcnry-Guestlast','Rcnry Guest Co','3 Rcnry Quay','','Rcnry-Dublin','D','D02 X285','IE','rcnry.guest@mail.test','+1 202-555-0110'),(8,104,'shipping','Rcnry-Guestfirst','Rcnry-Guestlast','','9 Rcnry Strasse','','Rcnry-Berlin','','10117','DE',NULL,''),(9,106,'billing','Rcnry-Bob','Rcnry-Builder','','1 Rcnry Platz','','Rcnry-Munich','','80331','DE','rcnry.bob@mail.test','+1 312-555-0190'),(10,106,'shipping','Rcnry-Bob','Rcnry-Builder','','4 Rcnry Ring Road','','Rcnry-Accra','','GA-183-8164','GH',NULL,''),(11,107,'billing','Rcnry-Nyfirst','Rcnry-Nylast','','350 Rcnry Avenue','','Rcnry-New York','NY','10001','US','rcnry.ny@mail.test','(212) 555-0187'),(12,107,'shipping','Rcnry-Nyfirst','Rcnry-Nylast','','2 Rcnry Lane','','Rcnry-Galway','G','H91 E2K3','IE',NULL,'');
/*!40000 ALTER TABLE `wp_wc_order_addresses` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_order_coupon_lookup`
--

DROP TABLE IF EXISTS `wp_wc_order_coupon_lookup`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_order_coupon_lookup` (
  `order_id` bigint unsigned NOT NULL,
  `coupon_id` bigint NOT NULL,
  `date_created` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `discount_amount` double DEFAULT 0 NOT NULL,
  PRIMARY KEY (`order_id`,`coupon_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_order_coupon_lookup`
--

LOCK TABLES `wp_wc_order_coupon_lookup` WRITE;
/*!40000 ALTER TABLE `wp_wc_order_coupon_lookup` DISABLE KEYS */;
INSERT INTO `wp_wc_order_coupon_lookup` VALUES (102,300,'2026-11-02 10:00:00',5);
/*!40000 ALTER TABLE `wp_wc_order_coupon_lookup` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_order_operational_data`
--

DROP TABLE IF EXISTS `wp_wc_order_operational_data`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_order_operational_data` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `order_id` bigint unsigned NULL,
  `created_via` varchar(100) NULL,
  `woocommerce_version` varchar(20) NULL,
  `prices_include_tax` tinyint(1) NULL,
  `coupon_usages_are_counted` tinyint(1) NULL,
  `download_permission_granted` tinyint(1) NULL,
  `cart_hash` varchar(100) NULL,
  `new_order_email_sent` tinyint(1) NULL,
  `order_key` varchar(100) NULL,
  `order_stock_reduced` tinyint(1) NULL,
  `date_paid_gmt` datetime NULL,
  `date_completed_gmt` datetime NULL,
  `shipping_tax_amount` decimal(26,8) NULL,
  `shipping_total_amount` decimal(26,8) NULL,
  `discount_tax_amount` decimal(26,8) NULL,
  `discount_total_amount` decimal(26,8) NULL,
  `recorded_sales` tinyint(1) NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `order_id` (`order_id`),
  KEY `order_key` (`order_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_order_operational_data`
--

LOCK TABLES `wp_wc_order_operational_data` WRITE;
/*!40000 ALTER TABLE `wp_wc_order_operational_data` DISABLE KEYS */;
INSERT INTO `wp_wc_order_operational_data` VALUES (1,101,'checkout','11.3.1',0,1,1,'kcnry0cart0hash0101',1,'wc_order_kcnry101key',1,'2026-11-01 09:00:00',NULL,1.00000000,5.00000000,0.00000000,0.00000000,1),(2,102,'checkout','11.3.1',0,1,1,'kcnry0cart0hash0102',1,'wc_order_kcnry102key',1,'2026-11-02 10:00:00',NULL,1.00000000,5.00000000,0.00000000,0.00000000,1),(3,103,'checkout','11.3.1',0,1,1,'kcnry0cart0hash0103',1,'wc_order_kcnry103key',1,'2026-11-03 11:00:00',NULL,1.00000000,5.00000000,0.00000000,0.00000000,1),(4,104,'checkout','11.3.1',0,1,1,'kcnry0cart0hash0104',1,'wc_order_kcnry104key',1,'2026-11-04 12:00:00',NULL,1.00000000,5.00000000,0.00000000,0.00000000,1),(5,106,'checkout','11.3.1',0,1,1,'kcnry0cart0hash0106',1,'wc_order_kcnry106key',1,'2026-11-06 14:00:00',NULL,1.00000000,5.00000000,0.00000000,0.00000000,1),(6,107,'checkout','11.3.1',0,1,1,'kcnry0cart0hash0107',1,'wc_order_kcnry107key',1,'2026-11-07 15:00:00',NULL,1.00000000,5.00000000,0.00000000,0.00000000,1),(7,105,'','11.3.1',0,0,0,'',0,'wc_order_kcnry105key',0,NULL,NULL,0.00000000,0.00000000,0.00000000,0.00000000,0);
/*!40000 ALTER TABLE `wp_wc_order_operational_data` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_order_product_lookup`
--

DROP TABLE IF EXISTS `wp_wc_order_product_lookup`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_order_product_lookup` (
  `order_item_id` bigint unsigned NOT NULL,
  `order_id` bigint unsigned NOT NULL,
  `product_id` bigint unsigned NOT NULL,
  `variation_id` bigint unsigned NOT NULL,
  `customer_id` bigint unsigned NULL,
  `date_created` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `product_qty` int NOT NULL,
  `product_net_revenue` double DEFAULT 0 NOT NULL,
  `product_gross_revenue` double DEFAULT 0 NOT NULL,
  `coupon_amount` double DEFAULT 0 NOT NULL,
  `tax_amount` double DEFAULT 0 NOT NULL,
  `shipping_amount` double DEFAULT 0 NOT NULL,
  `shipping_tax_amount` double DEFAULT 0 NOT NULL,
  PRIMARY KEY (`order_item_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_order_product_lookup`
--

LOCK TABLES `wp_wc_order_product_lookup` WRITE;
/*!40000 ALTER TABLE `wp_wc_order_product_lookup` DISABLE KEYS */;
INSERT INTO `wp_wc_order_product_lookup` VALUES (1,101,200,0,1,'2026-11-01 09:00:00',2,20,29,0,4,5,1);
/*!40000 ALTER TABLE `wp_wc_order_product_lookup` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_order_stats`
--

DROP TABLE IF EXISTS `wp_wc_order_stats`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_order_stats` (
  `order_id` bigint unsigned NOT NULL,
  `parent_id` bigint unsigned DEFAULT 0 NOT NULL,
  `date_created` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `date_created_gmt` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `date_paid` datetime DEFAULT '0000-00-00 00:00:00',
  `date_completed` datetime DEFAULT '0000-00-00 00:00:00',
  `num_items_sold` int DEFAULT 0 NOT NULL,
  `total_sales` double DEFAULT 0 NOT NULL,
  `tax_total` double DEFAULT 0 NOT NULL,
  `shipping_total` double DEFAULT 0 NOT NULL,
  `net_total` double DEFAULT 0 NOT NULL,
  `returning_customer` tinyint(1) DEFAULT NULL,
  `status` varchar(200) NOT NULL,
  `customer_id` bigint unsigned NOT NULL,
  `payment_method` varchar(100) DEFAULT NULL,
  `fulfillment_status` varchar(50) DEFAULT NULL,
  PRIMARY KEY (`order_id`),
  KEY `date_created` (`date_created`),
  KEY `customer_id` (`customer_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_order_stats`
--

LOCK TABLES `wp_wc_order_stats` WRITE;
/*!40000 ALTER TABLE `wp_wc_order_stats` DISABLE KEYS */;
INSERT INTO `wp_wc_order_stats` VALUES (101,0,'2026-11-01 09:00:00','2026-11-01 09:00:00','2026-11-01 09:00:00',NULL,2,29.00,5.00,5,20,0,'wc-processing',1,'bacs',NULL),(102,0,'2026-11-02 10:00:00','2026-11-02 10:00:00','2026-11-02 10:00:00',NULL,2,45.00,3.26,5,20,0,'wc-completed',1,'bacs',NULL),(103,0,'2026-11-03 11:00:00','2026-11-03 11:00:00','2026-11-03 11:00:00',NULL,2,11.30,1.30,5,20,0,'wc-on-hold',1,'cheque',NULL),(104,0,'2026-11-04 12:00:00','2026-11-04 12:00:00','2026-11-04 12:00:00',NULL,2,24.60,4.60,5,20,0,'wc-processing',3,'bacs',NULL),(106,0,'2026-11-06 14:00:00','2026-11-06 14:00:00','2026-11-06 14:00:00',NULL,2,23.80,3.80,5,20,0,'wc-completed',2,'paypal',NULL),(107,0,'2026-11-07 15:00:00','2026-11-07 15:00:00','2026-11-07 15:00:00',NULL,2,20.00,0.00,5,20,0,'wc-pending',3,'cod',NULL),(105,101,'2026-11-05 13:00:00','2026-11-05 13:00:00',NULL,NULL,0,-10,0,0,-10,0,'wc-completed',1,'bacs',NULL);
/*!40000 ALTER TABLE `wp_wc_order_stats` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_order_tax_lookup`
--

DROP TABLE IF EXISTS `wp_wc_order_tax_lookup`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_order_tax_lookup` (
  `order_id` bigint unsigned NOT NULL,
  `tax_rate_id` bigint unsigned NOT NULL,
  `date_created` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `shipping_tax` double DEFAULT 0 NOT NULL,
  `order_tax` double DEFAULT 0 NOT NULL,
  `total_tax` double DEFAULT 0 NOT NULL,
  PRIMARY KEY (`order_id`,`tax_rate_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_order_tax_lookup`
--

LOCK TABLES `wp_wc_order_tax_lookup` WRITE;
/*!40000 ALTER TABLE `wp_wc_order_tax_lookup` DISABLE KEYS */;
INSERT INTO `wp_wc_order_tax_lookup` VALUES (101,1,'2026-11-01 09:00:00',1,4,5);
/*!40000 ALTER TABLE `wp_wc_order_tax_lookup` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_orders`
--

DROP TABLE IF EXISTS `wp_wc_orders`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_orders` (
  `id` bigint unsigned NOT NULL,
  `status` varchar(20) NULL,
  `currency` varchar(10) NULL,
  `type` varchar(20) NULL,
  `tax_amount` decimal(26,8) NULL,
  `total_amount` decimal(26,8) NULL,
  `customer_id` bigint unsigned NULL,
  `billing_email` varchar(320) NULL,
  `date_created_gmt` datetime NULL,
  `date_updated_gmt` datetime NULL,
  `parent_order_id` bigint unsigned NULL,
  `payment_method` varchar(100) NULL,
  `payment_method_title` text NULL,
  `transaction_id` varchar(100) NULL,
  `ip_address` varchar(100) NULL,
  `user_agent` text NULL,
  `customer_note` text NULL,
  PRIMARY KEY (`id`),
  KEY `status` (`status`),
  KEY `customer_id_billing_email` (`customer_id`,`billing_email`(171))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_orders`
--

LOCK TABLES `wp_wc_orders` WRITE;
/*!40000 ALTER TABLE `wp_wc_orders` DISABLE KEYS */;
INSERT INTO `wp_wc_orders` VALUES (101,'wc-processing','GBP','shop_order',5.00000000,29.00000000,23,'rcnry.ada@mail.test','2026-11-01 09:00:00','2026-11-01 09:00:00',0,'bacs','Direct bank transfer','kcnry-txn-101','192.0.2.10','Mozilla/5.0 rcnry-ua-101','Rcnry: leave the parcel at the back door'),(102,'wc-completed','GBP','shop_order',3.26000000,45.00000000,23,'rcnry.ada@mail.test','2026-11-02 10:00:00','2026-11-02 10:00:00',0,'bacs','Direct bank transfer','kcnry-txn-102','192.0.2.10','Mozilla/5.0 rcnry-ua-102','Rcnry: it is a gift, no invoice in the box'),(103,'wc-on-hold','GBP','shop_order',1.30000000,11.30000000,23,'rcnry.augusta@mail.test','2026-11-03 11:00:00','2026-11-03 11:00:00',0,'cheque','Check payments','','192.0.2.10','Mozilla/5.0 rcnry-ua-103',''),(104,'wc-processing','GBP','shop_order',4.60000000,24.60000000,0,'rcnry.guest@mail.test','2026-11-04 12:00:00','2026-11-04 12:00:00',0,'bacs','Direct bank transfer','kcnry-txn-104','192.0.2.20','Mozilla/5.0 rcnry-ua-104','Rcnry: call before delivery'),(105,'wc-completed','GBP','shop_order_refund',0.00000000,-10.00000000,0,NULL,'2026-11-05 13:00:00','2026-11-05 13:00:00',101,NULL,NULL,NULL,NULL,NULL,NULL),(106,'wc-completed','GBP','shop_order',3.80000000,23.80000000,24,'rcnry.bob@mail.test','2026-11-06 14:00:00','2026-11-06 14:00:00',0,'paypal','PayPal','kcnry-txn-106','198.51.100.7','Mozilla/5.0 rcnry-ua-106',''),(107,'wc-pending','GBP','shop_order',0.00000000,20.00000000,0,'rcnry.ny@mail.test','2026-11-07 15:00:00','2026-11-07 15:00:00',0,'cod','Cash on delivery','','2001:db8:cafe::17','Mozilla/5.0 rcnry-ua-107','');
/*!40000 ALTER TABLE `wp_wc_orders` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_orders_meta`
--

DROP TABLE IF EXISTS `wp_wc_orders_meta`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_orders_meta` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `order_id` bigint unsigned NULL,
  `meta_key` varchar(255),
  `meta_value` text NULL,
  PRIMARY KEY (`id`),
  KEY `meta_key_value` (`meta_key`(100),`meta_value`(82)),
  KEY `order_id_meta_key_meta_value` (`order_id`,`meta_key`(100),`meta_value`(82))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_orders_meta`
--

LOCK TABLES `wp_wc_orders_meta` WRITE;
/*!40000 ALTER TABLE `wp_wc_orders_meta` DISABLE KEYS */;
INSERT INTO `wp_wc_orders_meta` VALUES (1,101,'_billing_address_index','Rcnry-Ada Rcnry-Lovelace Rcnry Analytics Ltd 12 Rcnry Road Flat Rcnry 3 Rcnry-Cambridge CB1 2AB GB rcnry.ada@mail.test +1 201-555-0142'),(2,101,'_shipping_address_index','Rcnry-Ada Rcnry-Lovelace 7 Rcnry Gracht Amsterdam 1012 AB NL +1 416-555-0175'),(3,101,'_wc_order_attribution_source_type','organic'),(4,101,'_wc_order_attribution_referrer','https://kcnry-search.test/'),(5,101,'_wc_order_attribution_user_agent','Mozilla/5.0 rcnry-attribution-101'),(6,101,'_billing_invoice_email','scnry.invoice@scnry-mail.it'),(7,101,'_wc_other/kcnry-gifts/gift-message','Please wrap it, thanks to scnry.gift@scnry-mail.it'),(8,102,'_billing_address_index','Rcnry-Ada Rcnry-Lovelace 12 Rcnry Road Rcnry-Cambridge cb1 2ab GB rcnry.ada@mail.test +1 201-555-0142'),(9,102,'_shipping_address_index','Rcnry-Giftfirst Rcnry-Giftlast Rcnry Gifts Inc 500 Rcnry Boulevard Suite Rcnry 9 Los Angeles CA 90012-3456 US (310) 555-0164'),(10,102,'_wc_order_attribution_source_type','organic'),(11,102,'_wc_order_attribution_referrer','https://kcnry-search.test/'),(12,102,'_wc_order_attribution_user_agent','Mozilla/5.0 rcnry-attribution-102'),(13,103,'_billing_address_index','Rcnry-Augusta Rcnry-King 24 Rcnry Street Rcnry-Ottawa ON K1A 0B1 CA rcnry.augusta@mail.test +1 613-555-0133'),(14,103,'_shipping_address_index',''),(15,103,'_wc_order_attribution_source_type','organic'),(16,103,'_wc_order_attribution_referrer','https://kcnry-search.test/'),(17,103,'_wc_order_attribution_user_agent','Mozilla/5.0 rcnry-attribution-103'),(18,104,'_billing_address_index','Rcnry-Guestfirst Rcnry-Guestlast Rcnry Guest Co 3 Rcnry Quay Rcnry-Dublin D D02 X285 IE rcnry.guest@mail.test +1 202-555-0110'),(19,104,'_shipping_address_index','Rcnry-Guestfirst Rcnry-Guestlast 9 Rcnry Strasse Rcnry-Berlin 10117 DE'),(20,104,'_wc_order_attribution_source_type','organic'),(21,104,'_wc_order_attribution_referrer','https://kcnry-search.test/'),(22,104,'_wc_order_attribution_user_agent','Mozilla/5.0 rcnry-attribution-104'),(23,106,'_billing_address_index','Rcnry-Bob Rcnry-Builder 1 Rcnry Platz Rcnry-Munich 80331 DE rcnry.bob@mail.test +1 312-555-0190'),(24,106,'_shipping_address_index','Rcnry-Bob Rcnry-Builder 4 Rcnry Ring Road Rcnry-Accra GA-183-8164 GH'),(25,106,'_wc_order_attribution_source_type','organic'),(26,106,'_wc_order_attribution_referrer','https://kcnry-search.test/'),(27,106,'_wc_order_attribution_user_agent','Mozilla/5.0 rcnry-attribution-106'),(28,106,'Payer first name','Rcnry-Bob'),(29,106,'Payer last name','Rcnry-Builder'),(30,106,'Payer PayPal address','rcnry.bob@mail.test'),(31,106,'Transaction ID','kcnry-txn-106'),(32,106,'Payment type','instant'),(33,106,'_paypal_capture_id','kcnry-capture-106'),(34,106,'_paypal_order_id','kcnry-paypal-order-106'),(35,107,'_billing_address_index','Rcnry-Nyfirst Rcnry-Nylast 350 Rcnry Avenue Rcnry-New York NY 10001 US rcnry.ny@mail.test (212) 555-0187'),(36,107,'_shipping_address_index','Rcnry-Nyfirst Rcnry-Nylast 2 Rcnry Lane Rcnry-Galway G H91 E2K3 IE'),(37,107,'_wc_order_attribution_source_type','organic'),(38,107,'_wc_order_attribution_referrer','https://kcnry-search.test/'),(39,107,'_wc_order_attribution_user_agent','Mozilla/5.0 rcnry-attribution-107'),(40,105,'_refund_amount','10.00'),(41,105,'_refund_reason','Rcnry broke the handle, refund half'),(42,105,'_refunded_by','1');
/*!40000 ALTER TABLE `wp_wc_orders_meta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_product_attributes_lookup`
--

DROP TABLE IF EXISTS `wp_wc_product_attributes_lookup`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_product_attributes_lookup` (
  `product_id` bigint NOT NULL,
  `product_or_parent_id` bigint NOT NULL,
  `taxonomy` varchar(32) NOT NULL,
  `term_id` bigint NOT NULL,
  `is_variation_attribute` tinyint(1) NOT NULL,
  `in_stock` tinyint(1) NOT NULL,
  PRIMARY KEY (`product_or_parent_id`,`term_id`,`product_id`,`taxonomy`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_product_attributes_lookup`
--

LOCK TABLES `wp_wc_product_attributes_lookup` WRITE;
/*!40000 ALTER TABLE `wp_wc_product_attributes_lookup` DISABLE KEYS */;
INSERT INTO `wp_wc_product_attributes_lookup` VALUES (200,200,'pa_fit',16,0,1);
/*!40000 ALTER TABLE `wp_wc_product_attributes_lookup` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_product_download_directories`
--

DROP TABLE IF EXISTS `wp_wc_product_download_directories`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_product_download_directories` (
  `url_id` bigint unsigned NOT NULL auto_increment,
  `url` varchar(256) NOT NULL,
  `enabled` tinyint(1) NOT NULL DEFAULT 0,
  PRIMARY KEY (`url_id`),
  KEY `url` (`url`(191))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_product_download_directories`
--

LOCK TABLES `wp_wc_product_download_directories` WRITE;
/*!40000 ALTER TABLE `wp_wc_product_download_directories` DISABLE KEYS */;
INSERT INTO `wp_wc_product_download_directories` VALUES (1,'https://kcnry-shop.test/wp-content/uploads/woocommerce_uploads/',1);
/*!40000 ALTER TABLE `wp_wc_product_download_directories` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_product_meta_lookup`
--

DROP TABLE IF EXISTS `wp_wc_product_meta_lookup`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_product_meta_lookup` (
  `product_id` bigint NOT NULL,
  `sku` varchar(100) NULL default '',
  `global_unique_id` varchar(100) NULL default '',
  `virtual` tinyint(1) NULL default 0,
  `downloadable` tinyint(1) NULL default 0,
  `min_price` decimal(19,4) NULL default NULL,
  `max_price` decimal(19,4) NULL default NULL,
  `onsale` tinyint(1) NULL default 0,
  `stock_quantity` double NULL default NULL,
  `stock_status` varchar(100) NULL default 'instock',
  `rating_count` bigint NULL default 0,
  `average_rating` decimal(3,2) NULL default 0.00,
  `total_sales` bigint NULL default 0,
  `tax_status` varchar(100) NULL default 'taxable',
  `tax_class` varchar(100) NULL default '',
  PRIMARY KEY (`product_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_product_meta_lookup`
--

LOCK TABLES `wp_wc_product_meta_lookup` WRITE;
/*!40000 ALTER TABLE `wp_wc_product_meta_lookup` DISABLE KEYS */;
INSERT INTO `wp_wc_product_meta_lookup` VALUES (200,'KCNRY-MUG','',0,1,10.0000,10.0000,0,NULL,'instock',1,5.00,4,'taxable','');
/*!40000 ALTER TABLE `wp_wc_product_meta_lookup` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_rate_limits`
--

DROP TABLE IF EXISTS `wp_wc_rate_limits`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_rate_limits` (
  `rate_limit_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `rate_limit_key` varchar(200) NOT NULL,
  `rate_limit_expiry` bigint unsigned NOT NULL,
  `rate_limit_remaining` smallint NOT NULL DEFAULT '0',
  PRIMARY KEY (`rate_limit_id`),
  UNIQUE KEY `rate_limit_key` (`rate_limit_key`(191))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_rate_limits`
--

LOCK TABLES `wp_wc_rate_limits` WRITE;
/*!40000 ALTER TABLE `wp_wc_rate_limits` DISABLE KEYS */;
INSERT INTO `wp_wc_rate_limits` VALUES (1,'store_api_request_70f9add596561e9e62a198c34fb2a76c',1764460800,25),(2,'stock_notifications_signup_ip_2d459f9e8eb3f880e28a2b04c5749f4802511d3ecb07d83472ce9af6c7a60ebf',1764460800,25),(3,'stock_notifications_signup_email_e006e915d063015a9ee1852d229fb0c1c71d8ed202f20d28eb5ca16013eb8949',1764460800,25),(4,'store_api_request_23',1764460800,25),(5,'add_payment_method_23',1764460800,25);
/*!40000 ALTER TABLE `wp_wc_rate_limits` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_reserved_stock`
--

DROP TABLE IF EXISTS `wp_wc_reserved_stock`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_reserved_stock` (
  `order_id` bigint NOT NULL,
  `product_id` bigint NOT NULL,
  `stock_quantity` double NOT NULL DEFAULT 0,
  `timestamp` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `expires` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  PRIMARY KEY (`order_id`,`product_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_reserved_stock`
--

LOCK TABLES `wp_wc_reserved_stock` WRITE;
/*!40000 ALTER TABLE `wp_wc_reserved_stock` DISABLE KEYS */;
INSERT INTO `wp_wc_reserved_stock` VALUES (107,200,2,'2026-11-07 15:00:00','2026-11-07 15:10:00');
/*!40000 ALTER TABLE `wp_wc_reserved_stock` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_stock_notificationmeta`
--

DROP TABLE IF EXISTS `wp_wc_stock_notificationmeta`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_stock_notificationmeta` (
  `meta_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `notification_id` bigint unsigned NOT NULL,
  `meta_key` varchar(255) DEFAULT NULL,
  `meta_value` longtext,
  PRIMARY KEY (`meta_id`),
  KEY `notification_id` (`notification_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_stock_notificationmeta`
--

LOCK TABLES `wp_wc_stock_notificationmeta` WRITE;
/*!40000 ALTER TABLE `wp_wc_stock_notificationmeta` DISABLE KEYS */;
INSERT INTO `wp_wc_stock_notificationmeta` VALUES (1,1,'verification_action_key','1764460800:$wp$rcnry-verification-key'),(2,1,'unsubscribe_action_key','1764460800:$wp$rcnry-unsubscribe-key'),(3,1,'posted_attributes','a:1:{s:13:\"attribute_fit\";s:4:\"slim\";}');
/*!40000 ALTER TABLE `wp_wc_stock_notificationmeta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_stock_notifications`
--

DROP TABLE IF EXISTS `wp_wc_stock_notifications`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_stock_notifications` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `product_id` bigint unsigned NOT NULL,
  `user_id` bigint unsigned NOT NULL DEFAULT 0,
  `user_email` varchar(100) NOT NULL,
  `status` varchar(20) NOT NULL,
  `date_created_gmt` datetime NOT NULL,
  `date_modified_gmt` datetime NULL,
  `date_confirmed_gmt` datetime NULL,
  `date_last_attempt_gmt` datetime NULL,
  `date_notified_gmt` datetime NULL,
  `date_cancelled_gmt` datetime NULL,
  `cancellation_source` varchar(50) NULL,
  PRIMARY KEY (`id`),
  KEY `product_id` (`product_id`),
  KEY `user_email` (`user_email`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_stock_notifications`
--

LOCK TABLES `wp_wc_stock_notifications` WRITE;
/*!40000 ALTER TABLE `wp_wc_stock_notifications` DISABLE KEYS */;
INSERT INTO `wp_wc_stock_notifications` VALUES (1,200,0,'rcnry.stocksub@mail.test','active','2026-11-10 09:00:00',NULL,'2026-11-10 09:05:00',NULL,NULL,NULL,NULL);
/*!40000 ALTER TABLE `wp_wc_stock_notifications` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_tax_rate_classes`
--

DROP TABLE IF EXISTS `wp_wc_tax_rate_classes`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_tax_rate_classes` (
  `tax_rate_class_id` bigint unsigned NOT NULL auto_increment,
  `name` varchar(200) NOT NULL DEFAULT '',
  `slug` varchar(200) NOT NULL DEFAULT '',
  PRIMARY KEY (`tax_rate_class_id`),
  UNIQUE KEY `slug` (`slug`(191))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_tax_rate_classes`
--

LOCK TABLES `wp_wc_tax_rate_classes` WRITE;
/*!40000 ALTER TABLE `wp_wc_tax_rate_classes` DISABLE KEYS */;
INSERT INTO `wp_wc_tax_rate_classes` VALUES (1,'Reduced rate','reduced-rate'),(2,'Zero rate','zero-rate');
/*!40000 ALTER TABLE `wp_wc_tax_rate_classes` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wc_webhooks`
--

DROP TABLE IF EXISTS `wp_wc_webhooks`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wc_webhooks` (
  `webhook_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `status` varchar(200) NOT NULL,
  `name` text NOT NULL,
  `user_id` bigint unsigned NOT NULL,
  `delivery_url` text NOT NULL,
  `secret` text NOT NULL,
  `topic` varchar(200) NOT NULL,
  `date_created` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `date_created_gmt` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `date_modified` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `date_modified_gmt` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `api_version` smallint NOT NULL,
  `failure_count` smallint NOT NULL DEFAULT '0',
  `pending_delivery` tinyint(1) NOT NULL DEFAULT '0',
  PRIMARY KEY (`webhook_id`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_webhooks`
--

LOCK TABLES `wp_wc_webhooks` WRITE;
/*!40000 ALTER TABLE `wp_wc_webhooks` DISABLE KEYS */;
INSERT INTO `wp_wc_webhooks` VALUES (1,'active','Rcnry order sync to the ERP',1,'https://rcnry-erp.mail.test/hooks/orders?token=rcnry-hook-token','rcnry-webhook-secret-0001','order.created','2026-10-01 09:00:00','2026-10-01 09:00:00','2026-10-01 09:00:00','2026-10-01 09:00:00',3,0,0);
/*!40000 ALTER TABLE `wp_wc_webhooks` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_woocommerce_api_keys`
--

DROP TABLE IF EXISTS `wp_woocommerce_api_keys`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_woocommerce_api_keys` (
  `key_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `description` varchar(200) NULL,
  `permissions` varchar(10) NOT NULL,
  `consumer_key` char(64) NOT NULL,
  `consumer_secret` char(43) NOT NULL,
  `nonces` longtext NULL,
  `truncated_key` char(7) NOT NULL,
  `last_access` datetime NULL default null,
  PRIMARY KEY (`key_id`),
  KEY `consumer_key` (`consumer_key`),
  KEY `consumer_secret` (`consumer_secret`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_woocommerce_api_keys`
--

LOCK TABLES `wp_woocommerce_api_keys` WRITE;
/*!40000 ALTER TABLE `wp_woocommerce_api_keys` DISABLE KEYS */;
INSERT INTO `wp_woocommerce_api_keys` VALUES (1,1,'Rcnry ERP sync key','read_write','rcnry0000000000000000000000000000000000000000000000000000000001','cs_rcnry0000000000000000000000000000000001','a:1:{i:1764460800;a:1:{i:0;s:15:\"rcnry-nonce-001\";}}','rcnry01','2026-11-30 10:00:00');
/*!40000 ALTER TABLE `wp_woocommerce_api_keys` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_woocommerce_attribute_taxonomies`
--

DROP TABLE IF EXISTS `wp_woocommerce_attribute_taxonomies`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_woocommerce_attribute_taxonomies` (
  `attribute_id` bigint unsigned NOT NULL auto_increment,
  `attribute_name` varchar(200) NOT NULL,
  `attribute_label` varchar(200) NULL,
  `attribute_type` varchar(20) NOT NULL,
  `attribute_orderby` varchar(20) NOT NULL,
  `attribute_public` int(1) NOT NULL DEFAULT 1,
  PRIMARY KEY (`attribute_id`),
  KEY `attribute_name` (`attribute_name`(20))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_woocommerce_attribute_taxonomies`
--

LOCK TABLES `wp_woocommerce_attribute_taxonomies` WRITE;
/*!40000 ALTER TABLE `wp_woocommerce_attribute_taxonomies` DISABLE KEYS */;
INSERT INTO `wp_woocommerce_attribute_taxonomies` VALUES (1,'fit','Fit','select','menu_order',0);
/*!40000 ALTER TABLE `wp_woocommerce_attribute_taxonomies` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_woocommerce_downloadable_product_permissions`
--

DROP TABLE IF EXISTS `wp_woocommerce_downloadable_product_permissions`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_woocommerce_downloadable_product_permissions` (
  `permission_id` bigint unsigned NOT NULL auto_increment,
  `download_id` varchar(36) NOT NULL,
  `product_id` bigint unsigned NOT NULL,
  `order_id` bigint unsigned NOT NULL DEFAULT 0,
  `order_key` varchar(200) NOT NULL,
  `user_email` varchar(200) NOT NULL,
  `user_id` bigint unsigned NULL,
  `downloads_remaining` varchar(9) NULL,
  `access_granted` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `access_expires` datetime NULL default null,
  `download_count` bigint unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`permission_id`),
  KEY `download_order_key_product` (`product_id`,`order_id`,`order_key`(16),`download_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_woocommerce_downloadable_product_permissions`
--

LOCK TABLES `wp_woocommerce_downloadable_product_permissions` WRITE;
/*!40000 ALTER TABLE `wp_woocommerce_downloadable_product_permissions` DISABLE KEYS */;
INSERT INTO `wp_woocommerce_downloadable_product_permissions` VALUES (1,'8f14e45f-ceea-467a-9575-kcnry0000001',200,101,'wc_order_kcnry101key','rcnry.ada@mail.test',23,'','2026-11-01 09:00:00',NULL,1),(2,'8f14e45f-ceea-467a-9575-kcnry0000001',200,104,'wc_order_kcnry104key','rcnry.guest@mail.test',0,'','2026-11-04 12:00:00',NULL,1);
/*!40000 ALTER TABLE `wp_woocommerce_downloadable_product_permissions` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_woocommerce_log`
--

DROP TABLE IF EXISTS `wp_woocommerce_log`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_woocommerce_log` (
  `log_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `timestamp` datetime NOT NULL,
  `level` smallint NOT NULL,
  `source` varchar(200) NOT NULL,
  `message` longtext NOT NULL,
  `context` longtext NULL,
  PRIMARY KEY (`log_id`),
  KEY `level` (`level`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_woocommerce_log`
--

LOCK TABLES `wp_woocommerce_log` WRITE;
/*!40000 ALTER TABLE `wp_woocommerce_log` DISABLE KEYS */;
INSERT INTO `wp_woocommerce_log` VALUES (1,'2026-11-01 09:01:05',200,'webhooks-delivery','Webhook 1 delivered.','{\n    \"webhook_id\": 1,\n    \"order_id\": 101\n}'),(2,'2026-11-01 09:02:00',400,'mailer','Could not send the receipt to scnry.log@scnry-mail.it','{}');
/*!40000 ALTER TABLE `wp_woocommerce_log` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_woocommerce_order_itemmeta`
--

DROP TABLE IF EXISTS `wp_woocommerce_order_itemmeta`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_woocommerce_order_itemmeta` (
  `meta_id` bigint unsigned NOT NULL auto_increment,
  `order_item_id` bigint unsigned NOT NULL,
  `meta_key` varchar(255) default NULL,
  `meta_value` longtext NULL,
  PRIMARY KEY (`meta_id`),
  KEY `order_item_id` (`order_item_id`),
  KEY `meta_key` (`meta_key`(32))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_woocommerce_order_itemmeta`
--

LOCK TABLES `wp_woocommerce_order_itemmeta` WRITE;
/*!40000 ALTER TABLE `wp_woocommerce_order_itemmeta` DISABLE KEYS */;
INSERT INTO `wp_woocommerce_order_itemmeta` VALUES (1,1,'_product_id','200'),(2,1,'_variation_id','0'),(3,1,'_qty','2'),(4,1,'_tax_class',''),(5,1,'_line_subtotal','20'),(6,1,'_line_subtotal_tax','4'),(7,1,'_line_total','20'),(8,1,'_line_tax','4'),(9,1,'_line_tax_data','a:2:{s:5:\"total\";a:1:{i:1;s:1:\"4\";}s:8:\"subtotal\";a:1:{i:1;s:1:\"4\";}}'),(10,1,'pa_fit','Men\'s \"slim\" fit'),(11,2,'method_id','flat_rate'),(12,2,'instance_id','1'),(13,2,'cost','5.00'),(14,2,'total_tax','1.00'),(15,2,'taxes','a:1:{s:5:\"total\";a:1:{i:1;s:1:\"1\";}}'),(16,2,'Items','Kcnry Mug &times; 2'),(17,3,'rate_id','1'),(18,3,'label','VAT'),(19,3,'compound',''),(20,3,'tax_amount','4'),(21,3,'shipping_tax_amount','1'),(22,3,'rate_percent','20'),(23,4,'discount_amount','5'),(24,4,'discount_amount_tax','0'),(25,4,'coupon_info','[300,\"kcnry10\",\"percent\",10]');
/*!40000 ALTER TABLE `wp_woocommerce_order_itemmeta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_woocommerce_order_items`
--

DROP TABLE IF EXISTS `wp_woocommerce_order_items`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_woocommerce_order_items` (
  `order_item_id` bigint unsigned NOT NULL auto_increment,
  `order_item_name` text NOT NULL,
  `order_item_type` varchar(200) NOT NULL default '',
  `order_id` bigint unsigned NOT NULL,
  PRIMARY KEY (`order_item_id`),
  KEY `order_id` (`order_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_woocommerce_order_items`
--

LOCK TABLES `wp_woocommerce_order_items` WRITE;
/*!40000 ALTER TABLE `wp_woocommerce_order_items` DISABLE KEYS */;
INSERT INTO `wp_woocommerce_order_items` VALUES (1,'Kcnry Mug','line_item',101),(2,'Flat rate','shipping',101),(3,'GB-VAT-1','tax',101),(4,'kcnry10','coupon',102);
/*!40000 ALTER TABLE `wp_woocommerce_order_items` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_woocommerce_payment_tokenmeta`
--

DROP TABLE IF EXISTS `wp_woocommerce_payment_tokenmeta`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_woocommerce_payment_tokenmeta` (
  `meta_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `payment_token_id` bigint unsigned NOT NULL,
  `meta_key` varchar(255) NULL,
  `meta_value` longtext NULL,
  PRIMARY KEY (`meta_id`),
  KEY `payment_token_id` (`payment_token_id`),
  KEY `meta_key` (`meta_key`(32))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_woocommerce_payment_tokenmeta`
--

LOCK TABLES `wp_woocommerce_payment_tokenmeta` WRITE;
/*!40000 ALTER TABLE `wp_woocommerce_payment_tokenmeta` DISABLE KEYS */;
INSERT INTO `wp_woocommerce_payment_tokenmeta` VALUES (1,1,'card_type','visa'),(2,1,'last4','7381'),(3,1,'expiry_year','2031'),(4,1,'expiry_month','09');
/*!40000 ALTER TABLE `wp_woocommerce_payment_tokenmeta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_woocommerce_payment_tokens`
--

DROP TABLE IF EXISTS `wp_woocommerce_payment_tokens`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_woocommerce_payment_tokens` (
  `token_id` bigint unsigned NOT NULL auto_increment,
  `gateway_id` varchar(200) NOT NULL,
  `token` text NOT NULL,
  `user_id` bigint unsigned NOT NULL DEFAULT '0',
  `type` varchar(200) NOT NULL,
  `is_default` tinyint(1) NOT NULL DEFAULT '0',
  PRIMARY KEY (`token_id`),
  KEY `user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_woocommerce_payment_tokens`
--

LOCK TABLES `wp_woocommerce_payment_tokens` WRITE;
/*!40000 ALTER TABLE `wp_woocommerce_payment_tokens` DISABLE KEYS */;
INSERT INTO `wp_woocommerce_payment_tokens` VALUES (1,'kcnry_gateway','rcnry-card-token-0001',23,'CC',1);
/*!40000 ALTER TABLE `wp_woocommerce_payment_tokens` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_woocommerce_sessions`
--

DROP TABLE IF EXISTS `wp_woocommerce_sessions`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_woocommerce_sessions` (
  `session_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `session_key` char(32) NOT NULL,
  `session_value` longtext NOT NULL,
  `session_expiry` bigint unsigned NOT NULL,
  PRIMARY KEY (`session_id`),
  UNIQUE KEY `session_key` (`session_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_woocommerce_sessions`
--

LOCK TABLES `wp_woocommerce_sessions` WRITE;
/*!40000 ALTER TABLE `wp_woocommerce_sessions` DISABLE KEYS */;
INSERT INTO `wp_woocommerce_sessions` VALUES (1,'23','a:6:{s:4:\"cart\";s:503:\"a:1:{s:32:\"c4ca4238a0b923820dcc509a6f75849b\";a:11:{s:3:\"key\";s:32:\"c4ca4238a0b923820dcc509a6f75849b\";s:10:\"product_id\";i:200;s:12:\"variation_id\";i:0;s:9:\"variation\";a:1:{s:13:\"attribute_fit\";s:23:\"Men\'s \"slim\" fit \\ tall\";}s:8:\"quantity\";i:2;s:9:\"data_hash\";s:32:\"b5c1d5ca8bae6d4896cf1807cdf763f0\";s:13:\"line_tax_data\";a:2:{s:8:\"subtotal\";a:1:{i:1;s:1:\"4\";}s:5:\"total\";a:1:{i:1;s:1:\"4\";}}s:13:\"line_subtotal\";s:2:\"20\";s:17:\"line_subtotal_tax\";s:1:\"4\";s:10:\"line_total\";s:2:\"20\";s:8:\"line_tax\";s:1:\"4\";}}\";s:11:\"cart_totals\";s:57:\"a:2:{s:8:\"subtotal\";s:5:\"20.00\";s:5:\"total\";s:5:\"29.00\";}\";s:15:\"applied_coupons\";s:6:\"a:0:{}\";s:23:\"chosen_shipping_methods\";s:29:\"a:1:{i:0;s:11:\"flat_rate:1\";}\";s:23:\"store_api_customer_note\";s:34:\"Rcnry: ring twice at the side gate\";s:8:\"customer\";s:1103:\"a:28:{s:2:\"id\";s:2:\"23\";s:13:\"date_modified\";s:25:\"2026-11-30T10:00:00+00:00\";s:16:\"billing_postcode\";s:7:\"CB1 2AB\";s:12:\"billing_city\";s:15:\"Rcnry-Cambridge\";s:17:\"billing_address_1\";s:13:\"12 Rcnry Road\";s:15:\"billing_address\";s:13:\"12 Rcnry Road\";s:17:\"billing_address_2\";s:12:\"Flat Rcnry 3\";s:13:\"billing_state\";s:0:\"\";s:15:\"billing_country\";s:2:\"GB\";s:17:\"shipping_postcode\";s:7:\"1012 AB\";s:13:\"shipping_city\";s:9:\"Amsterdam\";s:18:\"shipping_address_1\";s:14:\"7 Rcnry Gracht\";s:16:\"shipping_address\";s:14:\"7 Rcnry Gracht\";s:18:\"shipping_address_2\";s:0:\"\";s:14:\"shipping_state\";s:0:\"\";s:16:\"shipping_country\";s:2:\"NL\";s:13:\"is_vat_exempt\";s:0:\"\";s:19:\"calculated_shipping\";s:1:\"1\";s:18:\"billing_first_name\";s:9:\"Rcnry-Ada\";s:17:\"billing_last_name\";s:14:\"Rcnry-Lovelace\";s:15:\"billing_company\";s:19:\"Rcnry Analytics Ltd\";s:13:\"billing_phone\";s:15:\"+1 201-555-0142\";s:13:\"billing_email\";s:19:\"rcnry.ada@mail.test\";s:19:\"shipping_first_name\";s:9:\"Rcnry-Ada\";s:18:\"shipping_last_name\";s:14:\"Rcnry-Lovelace\";s:16:\"shipping_company\";s:0:\"\";s:14:\"shipping_phone\";s:15:\"+1 416-555-0175\";s:9:\"meta_data\";a:0:{}}\";}',1765065600),(2,'t_kcnry0123456789abcdefghijklmno','a:2:{s:23:\"store_api_customer_note\";s:0:\"\";s:8:\"customer\";s:970:\"a:28:{s:2:\"id\";s:1:\"0\";s:13:\"date_modified\";s:25:\"2026-11-30T10:00:00+00:00\";s:16:\"billing_postcode\";s:8:\"SW1A 1AA\";s:12:\"billing_city\";s:12:\"Rcnry-London\";s:17:\"billing_address_1\";s:12:\"5 Rcnry Mews\";s:15:\"billing_address\";s:12:\"5 Rcnry Mews\";s:17:\"billing_address_2\";s:0:\"\";s:13:\"billing_state\";s:0:\"\";s:15:\"billing_country\";s:2:\"GB\";s:17:\"shipping_postcode\";s:0:\"\";s:13:\"shipping_city\";s:0:\"\";s:18:\"shipping_address_1\";s:0:\"\";s:16:\"shipping_address\";s:0:\"\";s:18:\"shipping_address_2\";s:0:\"\";s:14:\"shipping_state\";s:0:\"\";s:16:\"shipping_country\";s:2:\"GB\";s:13:\"is_vat_exempt\";s:0:\"\";s:19:\"calculated_shipping\";s:1:\"1\";s:18:\"billing_first_name\";s:13:\"Rcnry-Visitor\";s:17:\"billing_last_name\";s:12:\"Rcnry-Walker\";s:15:\"billing_company\";s:0:\"\";s:13:\"billing_phone\";s:0:\"\";s:13:\"billing_email\";s:23:\"rcnry.visitor@mail.test\";s:19:\"shipping_first_name\";s:0:\"\";s:18:\"shipping_last_name\";s:0:\"\";s:16:\"shipping_company\";s:0:\"\";s:14:\"shipping_phone\";s:0:\"\";s:9:\"meta_data\";a:0:{}}\";}',1765065600);
/*!40000 ALTER TABLE `wp_woocommerce_sessions` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_woocommerce_shipping_zone_locations`
--

DROP TABLE IF EXISTS `wp_woocommerce_shipping_zone_locations`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_woocommerce_shipping_zone_locations` (
  `location_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `zone_id` bigint unsigned NOT NULL,
  `location_code` varchar(200) NOT NULL,
  `location_type` varchar(40) NOT NULL,
  PRIMARY KEY (`location_id`),
  KEY `zone_id` (`zone_id`),
  KEY `location_type_code` (`location_type`(10),`location_code`(20))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_woocommerce_shipping_zone_locations`
--

LOCK TABLES `wp_woocommerce_shipping_zone_locations` WRITE;
/*!40000 ALTER TABLE `wp_woocommerce_shipping_zone_locations` DISABLE KEYS */;
INSERT INTO `wp_woocommerce_shipping_zone_locations` VALUES (1,1,'GB','country'),(2,1,'CB*','postcode'),(3,2,'DE','country'),(4,2,'10115...10179','postcode'),(5,3,'CA','country'),(6,3,'K1A*','postcode'),(7,4,'GB','country'),(8,5,'US:CA','state'),(9,6,'NA','continent'),(10,7,'EU','continent');
/*!40000 ALTER TABLE `wp_woocommerce_shipping_zone_locations` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_woocommerce_shipping_zone_methods`
--

DROP TABLE IF EXISTS `wp_woocommerce_shipping_zone_methods`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_woocommerce_shipping_zone_methods` (
  `zone_id` bigint unsigned NOT NULL,
  `instance_id` bigint unsigned NOT NULL auto_increment,
  `method_id` varchar(200) NOT NULL,
  `method_order` bigint unsigned NOT NULL,
  `is_enabled` tinyint(1) NOT NULL DEFAULT '1',
  PRIMARY KEY (`instance_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_woocommerce_shipping_zone_methods`
--

LOCK TABLES `wp_woocommerce_shipping_zone_methods` WRITE;
/*!40000 ALTER TABLE `wp_woocommerce_shipping_zone_methods` DISABLE KEYS */;
INSERT INTO `wp_woocommerce_shipping_zone_methods` VALUES (1,1,'flat_rate',1,1),(2,2,'flat_rate',1,1),(3,3,'flat_rate',1,1),(4,4,'flat_rate',1,1),(5,5,'flat_rate',1,1),(6,6,'flat_rate',1,1),(7,7,'flat_rate',1,1);
/*!40000 ALTER TABLE `wp_woocommerce_shipping_zone_methods` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_woocommerce_shipping_zones`
--

DROP TABLE IF EXISTS `wp_woocommerce_shipping_zones`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_woocommerce_shipping_zones` (
  `zone_id` bigint unsigned NOT NULL auto_increment,
  `zone_name` varchar(200) NOT NULL,
  `zone_order` bigint unsigned NOT NULL,
  PRIMARY KEY (`zone_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_woocommerce_shipping_zones`
--

LOCK TABLES `wp_woocommerce_shipping_zones` WRITE;
/*!40000 ALTER TABLE `wp_woocommerce_shipping_zones` DISABLE KEYS */;
INSERT INTO `wp_woocommerce_shipping_zones` VALUES (1,'Cambridge',1),(2,'Berlin',2),(3,'Ottawa',3),(4,'United Kingdom',4),(5,'California',5),(6,'North America',6),(7,'Europe',7);
/*!40000 ALTER TABLE `wp_woocommerce_shipping_zones` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_woocommerce_tax_rate_locations`
--

DROP TABLE IF EXISTS `wp_woocommerce_tax_rate_locations`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_woocommerce_tax_rate_locations` (
  `location_id` bigint unsigned NOT NULL auto_increment,
  `location_code` varchar(200) NOT NULL,
  `tax_rate_id` bigint unsigned NOT NULL,
  `location_type` varchar(40) NOT NULL,
  PRIMARY KEY (`location_id`),
  KEY `tax_rate_id` (`tax_rate_id`),
  KEY `location_type_code` (`location_type`(10),`location_code`(20))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_woocommerce_tax_rate_locations`
--

LOCK TABLES `wp_woocommerce_tax_rate_locations` WRITE;
/*!40000 ALTER TABLE `wp_woocommerce_tax_rate_locations` DISABLE KEYS */;
INSERT INTO `wp_woocommerce_tax_rate_locations` VALUES (1,'CB1*',2,'postcode'),(2,'SW1A1AA',3,'postcode'),(3,'90001...90099',4,'postcode'),(4,'LOS ANGELES',5,'city'),(5,'K1A0A0...K1A0M9',6,'postcode'),(6,'1012*',7,'postcode'),(7,'AMSTERDAM',7,'city'),(8,'D02X285',8,'postcode'),(9,'10115...10179',9,'postcode'),(10,'80331*',10,'postcode');
/*!40000 ALTER TABLE `wp_woocommerce_tax_rate_locations` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_woocommerce_tax_rates`
--

DROP TABLE IF EXISTS `wp_woocommerce_tax_rates`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_woocommerce_tax_rates` (
  `tax_rate_id` bigint unsigned NOT NULL auto_increment,
  `tax_rate_country` varchar(2) NOT NULL DEFAULT '',
  `tax_rate_state` varchar(200) NOT NULL DEFAULT '',
  `tax_rate` varchar(8) NOT NULL DEFAULT '',
  `tax_rate_name` varchar(200) NOT NULL DEFAULT '',
  `tax_rate_priority` bigint unsigned NOT NULL,
  `tax_rate_compound` int(1) NOT NULL DEFAULT 0,
  `tax_rate_shipping` int(1) NOT NULL DEFAULT 1,
  `tax_rate_order` bigint unsigned NOT NULL,
  `tax_rate_class` varchar(200) NOT NULL DEFAULT '',
  PRIMARY KEY (`tax_rate_id`),
  KEY `tax_rate_country` (`tax_rate_country`),
  KEY `tax_rate_priority` (`tax_rate_priority`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_woocommerce_tax_rates`
--

LOCK TABLES `wp_woocommerce_tax_rates` WRITE;
/*!40000 ALTER TABLE `wp_woocommerce_tax_rates` DISABLE KEYS */;
INSERT INTO `wp_woocommerce_tax_rates` VALUES (1,'GB','','20.0000','VAT',1,0,1,0,''),(2,'GB','','2.0000','Cambridge levy',2,0,1,1,''),(3,'GB','','5.0000','Westminster levy',2,0,1,2,''),(4,'US','CA','7.2500','CA state',1,0,1,3,''),(5,'US','CA','2.2500','LA county',2,0,1,4,''),(6,'CA','ON','13.0000','HST',1,0,1,5,''),(7,'NL','','21.0000','BTW Amsterdam',1,0,1,6,''),(8,'IE','','23.0000','VAT Dublin 2',1,0,1,7,''),(9,'DE','','19.0000','MwSt Berlin',1,0,1,8,''),(10,'DE','','7.0000','MwSt Munich',1,0,1,9,''),(11,'DE','','19.0000','MwSt',2,0,1,10,'');
/*!40000 ALTER TABLE `wp_woocommerce_tax_rates` ENABLE KEYS */;
UNLOCK TABLES;

/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2026-12-01 10:00:00
