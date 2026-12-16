-- MySQL dump 10.13  Distrib 8.4.3, for Linux (x86_64)
--
-- Host: localhost    Database: forms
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
-- Table structure for table `wp_2_gf_entry`
--

DROP TABLE IF EXISTS `wp_2_gf_entry`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_2_gf_entry` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `form_id` mediumint unsigned NOT NULL,
  `post_id` bigint unsigned DEFAULT NULL,
  `date_created` datetime NOT NULL,
  `date_updated` datetime DEFAULT NULL,
  `is_starred` tinyint NOT NULL DEFAULT '0',
  `is_read` tinyint NOT NULL DEFAULT '0',
  `ip` varchar(45) NOT NULL,
  `source_url` varchar(200) NOT NULL DEFAULT '',
  `user_agent` varchar(250) NOT NULL DEFAULT '',
  `currency` varchar(5) DEFAULT NULL,
  `payment_status` varchar(15) DEFAULT NULL,
  `payment_date` datetime DEFAULT NULL,
  `payment_amount` decimal(19,2) DEFAULT NULL,
  `payment_method` varchar(30) DEFAULT NULL,
  `transaction_id` varchar(50) DEFAULT NULL,
  `is_fulfilled` tinyint DEFAULT NULL,
  `created_by` bigint unsigned DEFAULT NULL,
  `transaction_type` tinyint DEFAULT NULL,
  `status` varchar(20) NOT NULL DEFAULT 'active',
  `source_id` bigint unsigned DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_2_gf_entry`
--

LOCK TABLES `wp_2_gf_entry` WRITE;
/*!40000 ALTER TABLE `wp_2_gf_entry` DISABLE KEYS */;
INSERT INTO `wp_2_gf_entry` VALUES (1,1,NULL,'2026-12-01 10:00:00','2026-12-01 10:00:00',0,0,{{ip4 f 45}},'https://kcnry-forms.test/two/','',NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,'active',NULL);
/*!40000 ALTER TABLE `wp_2_gf_entry` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_2_gf_entry_meta`
--

DROP TABLE IF EXISTS `wp_2_gf_entry_meta`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_2_gf_entry_meta` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `form_id` mediumint unsigned NOT NULL DEFAULT '0',
  `entry_id` bigint unsigned NOT NULL,
  `meta_key` varchar(255) DEFAULT NULL,
  `meta_value` longtext,
  `item_index` varchar(60) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_2_gf_entry_meta`
--

LOCK TABLES `wp_2_gf_entry_meta` WRITE;
/*!40000 ALTER TABLE `wp_2_gf_entry_meta` DISABLE KEYS */;
INSERT INTO `wp_2_gf_entry_meta` VALUES (1,1,1,'1',{{filler 20 4294967295}},''),(2,1,1,'3',{{filler 38 4294967295}},'');
/*!40000 ALTER TABLE `wp_2_gf_entry_meta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_2_gf_form`
--

DROP TABLE IF EXISTS `wp_2_gf_form`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_2_gf_form` (
  `id` mediumint unsigned NOT NULL AUTO_INCREMENT,
  `title` varchar(150) NOT NULL,
  `date_created` datetime NOT NULL,
  `date_updated` datetime DEFAULT NULL,
  `is_active` tinyint NOT NULL DEFAULT '1',
  `is_trash` tinyint NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_2_gf_form`
--

LOCK TABLES `wp_2_gf_form` WRITE;
/*!40000 ALTER TABLE `wp_2_gf_form` DISABLE KEYS */;
INSERT INTO `wp_2_gf_form` VALUES (1,'Kcnry site two','2026-12-01 10:00:00','2026-12-01 10:00:00',1,0);
/*!40000 ALTER TABLE `wp_2_gf_form` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_2_gf_form_meta`
--

DROP TABLE IF EXISTS `wp_2_gf_form_meta`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_2_gf_form_meta` (
  `form_id` mediumint unsigned NOT NULL,
  `display_meta` longtext,
  `entries_grid_meta` longtext,
  `confirmations` longtext,
  `notifications` longtext,
  PRIMARY KEY (`form_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_2_gf_form_meta`
--

LOCK TABLES `wp_2_gf_form_meta` WRITE;
/*!40000 ALTER TABLE `wp_2_gf_form_meta` DISABLE KEYS */;
INSERT INTO `wp_2_gf_form_meta` VALUES (1,'{\"title\":\"Kcnry site two\",\"id\":1,\"fields\":[{\"type\":\"text\",\"id\":1,\"label\":\"Title\"},{\"type\":\"textarea\",\"id\":3,\"label\":\"Message\"}]}',NULL,'{}','{}');
/*!40000 ALTER TABLE `wp_2_gf_form_meta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_ff_scheduled_actions`
--

DROP TABLE IF EXISTS `wp_ff_scheduled_actions`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_ff_scheduled_actions` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `action` varchar(255) DEFAULT NULL,
  `form_id` bigint unsigned DEFAULT NULL,
  `origin_id` bigint unsigned DEFAULT NULL,
  `feed_id` bigint unsigned DEFAULT NULL,
  `type` varchar(255) DEFAULT 'submission_action',
  `status` varchar(255) DEFAULT NULL,
  `data` longtext,
  `note` tinytext,
  `retry_count` int unsigned DEFAULT '0',
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_ff_scheduled_actions`
--

LOCK TABLES `wp_ff_scheduled_actions` WRITE;
/*!40000 ALTER TABLE `wp_ff_scheduled_actions` DISABLE KEYS */;
INSERT INTO `wp_ff_scheduled_actions` VALUES (1,'fluentform_mailchimp_feed',1,1,3,'submission_action','pending','','',0,'2026-12-01 10:00:00','2026-12-01 10:00:00');
/*!40000 ALTER TABLE `wp_ff_scheduled_actions` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_fluentform_draft_submissions`
--

DROP TABLE IF EXISTS `wp_fluentform_draft_submissions`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_fluentform_draft_submissions` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `form_id` int unsigned DEFAULT NULL,
  `hash` varchar(255) NOT NULL,
  `type` varchar(255) DEFAULT 'step_data',
  `step_completed` int unsigned NOT NULL,
  `user_id` int unsigned NOT NULL,
  `response` longtext,
  `source_url` varchar(255) DEFAULT NULL,
  `browser` varchar(45) DEFAULT NULL,
  `device` varchar(45) DEFAULT NULL,
  `ip` varchar(45) DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_fluentform_draft_submissions`
--

LOCK TABLES `wp_fluentform_draft_submissions` WRITE;
/*!40000 ALTER TABLE `wp_fluentform_draft_submissions` DISABLE KEYS */;
INSERT INTO `wp_fluentform_draft_submissions` VALUES (1,1,'','step_data',1,23,'{\"names\":{\"first_name\":\"{{~first ada adafirst}}\",\"last_name\":\"{{~last ada adalast}}\"},\"email\":\"{{~email ada}}\",\"phone\":\"{{~phone p1 +1 201-555-0142}}\",\"address_1\":{\"address_line_1\":\"1 Example Street\",\"city\":\"Example City\",\"country\":\"GB\"},\"description\":\"{{~filler 29}}\",\"hidden\":\"{{~filler 15}}\",\"input_text\":\"{{~filler 18}}\",\"password\":\"\"}','https://kcnry-forms.test/kcnry-contact/','Chrome','desktop',{{ip4 a 45}},'2026-12-01 10:00:00','2026-12-01 10:00:00');
/*!40000 ALTER TABLE `wp_fluentform_draft_submissions` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_fluentform_entry_details`
--

DROP TABLE IF EXISTS `wp_fluentform_entry_details`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_fluentform_entry_details` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `form_id` bigint unsigned DEFAULT NULL,
  `submission_id` bigint unsigned DEFAULT NULL,
  `field_name` varchar(255) DEFAULT NULL,
  `sub_field_name` varchar(255) DEFAULT NULL,
  `field_value` longtext,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_fluentform_entry_details`
--

LOCK TABLES `wp_fluentform_entry_details` WRITE;
/*!40000 ALTER TABLE `wp_fluentform_entry_details` DISABLE KEYS */;
INSERT INTO `wp_fluentform_entry_details` VALUES (1,1,1,'names','first_name',{{first ada adafirst 4294967295}}),(2,1,1,'names','last_name',{{last ada adalast 4294967295}}),(3,1,1,'email','',{{email ada 4294967295}}),(4,1,1,'phone','',{{phone p1 4294967295 +1 201-555-0142}}),(5,1,1,'address_1','address_line_1','1 Example Street'),(6,1,1,'address_1','address_line_2','1 Example Street'),(7,1,1,'address_1','city','Example City'),(8,1,1,'address_1','zip',{{postcode cb12ab 4294967295 GB CB1 2AB}}),(9,1,1,'address_1','country','GB'),(10,1,1,'description','',{{filler 29 4294967295}}),(11,1,1,'file-upload','0',{{file ffcv 4294967295 https://kcnry-forms.test/wp-content/uploads/fluentform/ff-0a1b2c3d4e5f60718293a4b5c6d7e8f9-ff-Rcnry-Ada-CV.pdf}}),(12,1,1,'repeater_field','0','a:2:{i:0;s:13:\"{{~filler 13}}\";i:1;s:1:\"7\";}'),(13,1,1,'dropdown','','Kcnry Gold'),(14,1,1,'datetime','','2026-12-01'),(15,1,1,'hidden','',{{filler 16 4294967295}}),(16,1,1,'input_text','',{{filler 19 4294967295}}),(17,1,1,'password','','');
/*!40000 ALTER TABLE `wp_fluentform_entry_details` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_fluentform_form_analytics`
--

DROP TABLE IF EXISTS `wp_fluentform_form_analytics`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_fluentform_form_analytics` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `form_id` int unsigned DEFAULT NULL,
  `user_id` int unsigned DEFAULT NULL,
  `source_url` varchar(255) NOT NULL,
  `platform` char(30) DEFAULT NULL,
  `browser` char(30) DEFAULT NULL,
  `city` varchar(100) DEFAULT NULL,
  `country` varchar(100) DEFAULT NULL,
  `ip` char(15) DEFAULT NULL,
  `count` int DEFAULT '1',
  `created_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_fluentform_form_analytics`
--

LOCK TABLES `wp_fluentform_form_analytics` WRITE;
/*!40000 ALTER TABLE `wp_fluentform_form_analytics` DISABLE KEYS */;
INSERT INTO `wp_fluentform_form_analytics` VALUES (1,1,23,'https://kcnry-forms.test/kcnry-contact/','desktop','Chrome','','GB',{{ip4 a 15}},3,'2026-12-01 10:00:00');
/*!40000 ALTER TABLE `wp_fluentform_form_analytics` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_fluentform_form_meta`
--

DROP TABLE IF EXISTS `wp_fluentform_form_meta`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_fluentform_form_meta` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `form_id` int unsigned DEFAULT NULL,
  `meta_key` varchar(255) NOT NULL,
  `value` longtext,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_fluentform_form_meta`
--

LOCK TABLES `wp_fluentform_form_meta` WRITE;
/*!40000 ALTER TABLE `wp_fluentform_form_meta` DISABLE KEYS */;
INSERT INTO `wp_fluentform_form_meta` VALUES (1,1,'formSettings','{\"confirmation\":{\"redirectTo\":\"samePage\",\"messageToShow\":\"Thanks! Questions? Write to {{~email ffhelp}}.\"}}'),(2,1,'notifications','{\"name\":\"Admin Notification\",\"sendTo\":{\"type\":\"email\",\"email\":\"{{~email ffto}}, {wp.admin_email}\",\"field\":\"\",\"routing\":[{\"email\":\"{{~email ffroute}}\",\"field\":\"dropdown\",\"operator\":\"=\",\"value\":\"Kcnry Gold\"}]},\"fromName\":\"{{~author fffrom}}\",\"fromEmail\":\"{{~email fffrom}}\",\"replyTo\":\"{{~email ffreply}}\",\"bcc\":\"{{~email ffbcc}}\",\"cc\":\"{{~email ffcc}}, {inputs.email}\",\"subject\":\"New entry from {inputs.names.first_name}\",\"message\":\"<p>{all_data}<\\/p>\",\"enabled\":true}'),(3,1,'admin_approval_settings','{\"status\":\"yes\",\"auto_approve\":\"no\",\"notification_emails\":\"{{~email ffapprove}}, {wp.admin_email}\",\"email_subject\":\"Approve an entry of {form_title}\"}'),(4,1,'_payment_settings','{\"currency\":\"GBP\",\"stripe_account_type\":\"custom\",\"stripe_custom_config\":{\"payment_mode\":\"live\",\"publishable_key\":\"{{~any}}\",\"secret_key\":\"\"}}'),(5,1,'slack','{\"enabled\":true,\"webhook\":\"\"}'),(6,1,'fluentform_webhook_feed','{\"name\":\"Kcnry webhook\",\"request_url\":\"\",\"request_method\":\"POST\",\"request_format\":\"json\",\"request_headers\":[{\"key\":\"\",\"value\":\"\"}],\"enabled\":true}'),(7,1,'zapier_feed','{\"name\":\"Kcnry Zapier\",\"url\":\"\",\"enabled\":true}');
/*!40000 ALTER TABLE `wp_fluentform_form_meta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_fluentform_forms`
--

DROP TABLE IF EXISTS `wp_fluentform_forms`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_fluentform_forms` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `title` varchar(255) NOT NULL,
  `status` varchar(45) DEFAULT 'Draft',
  `appearance_settings` text,
  `form_fields` longtext,
  `has_payment` tinyint(1) NOT NULL DEFAULT '0',
  `type` varchar(45) DEFAULT NULL,
  `conditions` text,
  `created_by` int DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_fluentform_forms`
--

LOCK TABLES `wp_fluentform_forms` WRITE;
/*!40000 ALTER TABLE `wp_fluentform_forms` DISABLE KEYS */;
INSERT INTO `wp_fluentform_forms` VALUES (1,'Kcnry FF form','published',NULL,'{\"fields\":[{\"index\":0,\"element\":\"input_name\",\"attributes\":{\"name\":\"names\"},\"fields\":{\"first_name\":{\"element\":\"input_text\",\"attributes\":{\"name\":\"first_name\"}},\"last_name\":{\"element\":\"input_text\",\"attributes\":{\"name\":\"last_name\"}}}},{\"index\":1,\"element\":\"input_email\",\"attributes\":{\"name\":\"email\"}},{\"index\":2,\"element\":\"phone\",\"attributes\":{\"name\":\"phone\"}},{\"index\":3,\"element\":\"address\",\"attributes\":{\"name\":\"address_1\"},\"fields\":{\"address_line_1\":{\"element\":\"input_text\",\"attributes\":{\"name\":\"address_line_1\"}},\"address_line_2\":{\"element\":\"input_text\",\"attributes\":{\"name\":\"address_line_2\"}},\"city\":{\"element\":\"input_text\",\"attributes\":{\"name\":\"city\"}},\"state\":{\"element\":\"input_text\",\"attributes\":{\"name\":\"state\"}},\"zip\":{\"element\":\"input_text\",\"attributes\":{\"name\":\"zip\"}},\"country\":{\"element\":\"select_country\",\"attributes\":{\"name\":\"country\"}}}},{\"index\":4,\"element\":\"textarea\",\"attributes\":{\"name\":\"description\"}},{\"index\":5,\"element\":\"input_file\",\"attributes\":{\"name\":\"file-upload\"}},{\"index\":6,\"element\":\"repeater_field\",\"attributes\":{\"name\":\"repeater_field\"},\"fields\":[{\"element\":\"input_text\",\"attributes\":{\"name\":\"child_name\"}},{\"element\":\"input_number\",\"attributes\":{\"name\":\"child_age\"}}]},{\"index\":7,\"element\":\"select\",\"attributes\":{\"name\":\"dropdown\"}},{\"index\":8,\"element\":\"input_date\",\"attributes\":{\"name\":\"datetime\"}},{\"index\":9,\"element\":\"input_hidden\",\"attributes\":{\"name\":\"hidden\"}},{\"index\":10,\"element\":\"input_password\",\"attributes\":{\"name\":\"password\"}},{\"index\":11,\"element\":\"container\",\"columns\":[{\"fields\":[{\"element\":\"input_text\",\"attributes\":{\"name\":\"input_text\"}}]}]}],\"submitButton\":{\"element\":\"button\",\"attributes\":{\"type\":\"submit\"}}}',1,'form',NULL,1,'2026-12-01 10:00:00','2026-12-01 10:00:00');
/*!40000 ALTER TABLE `wp_fluentform_forms` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_fluentform_logs`
--

DROP TABLE IF EXISTS `wp_fluentform_logs`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_fluentform_logs` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `parent_source_id` int unsigned DEFAULT NULL,
  `source_type` varchar(255) DEFAULT NULL,
  `source_id` int unsigned DEFAULT NULL,
  `component` varchar(255) DEFAULT NULL,
  `status` char(30) DEFAULT NULL,
  `title` varchar(255) NOT NULL,
  `description` longtext,
  `created_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_fluentform_logs`
--

LOCK TABLES `wp_fluentform_logs` WRITE;
/*!40000 ALTER TABLE `wp_fluentform_logs` DISABLE KEYS */;
INSERT INTO `wp_fluentform_logs` VALUES (1,1,'submission_item',1,'EmailNotification','success','Email Notification broadcasted','','2026-12-01 10:00:00');
/*!40000 ALTER TABLE `wp_fluentform_logs` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_fluentform_order_items`
--

DROP TABLE IF EXISTS `wp_fluentform_order_items`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_fluentform_order_items` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `form_id` int unsigned NOT NULL,
  `submission_id` int unsigned NOT NULL,
  `type` varchar(255) DEFAULT 'single',
  `parent_holder` varchar(255) DEFAULT NULL,
  `billing_interval` varchar(255) DEFAULT NULL,
  `item_name` varchar(255) DEFAULT NULL,
  `quantity` int DEFAULT '1',
  `item_price` int DEFAULT NULL,
  `line_total` int DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_fluentform_order_items`
--

LOCK TABLES `wp_fluentform_order_items` WRITE;
/*!40000 ALTER TABLE `wp_fluentform_order_items` DISABLE KEYS */;
INSERT INTO `wp_fluentform_order_items` VALUES (1,1,1,'single','kcnry_plan',NULL,'Kcnry Gold',1,1000,1000,'2026-12-01 10:00:00','2026-12-01 10:00:00');
/*!40000 ALTER TABLE `wp_fluentform_order_items` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_fluentform_submission_meta`
--

DROP TABLE IF EXISTS `wp_fluentform_submission_meta`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_fluentform_submission_meta` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `response_id` bigint unsigned DEFAULT NULL,
  `form_id` int unsigned DEFAULT NULL,
  `meta_key` varchar(45) DEFAULT NULL,
  `value` longtext,
  `status` varchar(45) DEFAULT NULL,
  `user_id` int unsigned DEFAULT NULL,
  `name` varchar(45) DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_fluentform_submission_meta`
--

LOCK TABLES `wp_fluentform_submission_meta` WRITE;
/*!40000 ALTER TABLE `wp_fluentform_submission_meta` DISABLE KEYS */;
INSERT INTO `wp_fluentform_submission_meta` VALUES (1,1,1,'_notes',{{filler 27 4294967295}},'info',1,{{author - ffstaff 45}},'2026-12-01 10:00:00','2026-12-01 10:00:00'),(2,1,1,'_entry_uid_hash','',NULL,NULL,NULL,'2026-12-01 10:00:00','2026-12-01 10:00:00'),(3,1,1,'stripe_session_id','cs_kcnryFf01',NULL,NULL,NULL,'2026-12-01 10:00:00','2026-12-01 10:00:00'),(4,1,1,'__created_user_id','23',NULL,NULL,NULL,'2026-12-01 10:00:00','2026-12-01 10:00:00');
/*!40000 ALTER TABLE `wp_fluentform_submission_meta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_fluentform_submissions`
--

DROP TABLE IF EXISTS `wp_fluentform_submissions`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_fluentform_submissions` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `form_id` int unsigned DEFAULT NULL,
  `serial_number` int unsigned DEFAULT NULL,
  `response` longtext,
  `source_url` varchar(255) DEFAULT NULL,
  `user_id` int unsigned DEFAULT NULL,
  `status` varchar(45) DEFAULT 'unread',
  `is_favourite` tinyint(1) NOT NULL DEFAULT '0',
  `browser` varchar(45) DEFAULT NULL,
  `device` varchar(45) DEFAULT NULL,
  `ip` varchar(45) DEFAULT NULL,
  `city` varchar(45) DEFAULT NULL,
  `country` varchar(45) DEFAULT NULL,
  `payment_status` varchar(45) DEFAULT NULL,
  `payment_method` varchar(45) DEFAULT NULL,
  `payment_type` varchar(45) DEFAULT NULL,
  `currency` varchar(45) DEFAULT NULL,
  `payment_total` float DEFAULT NULL,
  `total_paid` float DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_fluentform_submissions`
--

LOCK TABLES `wp_fluentform_submissions` WRITE;
/*!40000 ALTER TABLE `wp_fluentform_submissions` DISABLE KEYS */;
INSERT INTO `wp_fluentform_submissions` VALUES (1,1,1,'{\"__fluent_form_embded_post_id\":\"12\",\"_wp_http_referer\":\"\\/kcnry-contact\\/\",\"names\":{\"first_name\":\"{{~first ada adafirst}}\",\"last_name\":\"{{~last ada adalast}}\"},\"email\":\"{{~email ada}}\",\"phone\":\"{{~phone p1 +1 201-555-0142}}\",\"address_1\":{\"address_line_1\":\"1 Example Street\",\"address_line_2\":\"1 Example Street\",\"city\":\"Example City\",\"state\":\"\",\"zip\":\"{{~postcode cb12ab GB CB1 2AB}}\",\"country\":\"GB\"},\"description\":\"{{~filler 29}}\",\"file-upload\":[\"{{~file ffcv https://kcnry-forms.test/wp-content/uploads/fluentform/ff-0a1b2c3d4e5f60718293a4b5c6d7e8f9-ff-Rcnry-Ada-CV.pdf}}\"],\"repeater_field\":[[\"{{~filler 13}}\",\"7\"]],\"dropdown\":\"Kcnry Gold\",\"datetime\":\"2026-12-01\",\"hidden\":\"{{~filler 16}}\",\"password\":\"\",\"input_text\":\"{{~filler 19}}\",\"g-recaptcha-response\":\"\",\"h-captcha-response\":\"\",\"cf-turnstile-response\":\"\",\"__stripe_payment_method_id\":\"\",\"__checkout_billing_address_details\":{\"line1\":\"1 Example Street\",\"line2\":\"1 Example Street\",\"city\":\"Example City\",\"state\":\"\",\"postal_code\":\"{{~postcode cb12ab GB CB1 2AB}}\",\"country\":\"GB\"},\"__stripe_phone\":\"{{~phone p1 +1 201-555-0142}}\",\"__stripe_name\":\"{{~first ada adafirst}} {{~last ada adalast}}\",\"__stripe_email\":\"{{~email ada}}\"}','https://kcnry-forms.test/kcnry-contact/?ref={{~email ref}}',23,'read',0,'Chrome','desktop',{{ip4 a 45}},NULL,'GB','paid','stripe','product','GBP',1000,1000,'2026-12-01 10:00:00','2026-12-01 10:00:00');
/*!40000 ALTER TABLE `wp_fluentform_submissions` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_fluentform_subscriptions`
--

DROP TABLE IF EXISTS `wp_fluentform_subscriptions`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_fluentform_subscriptions` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `submission_id` int unsigned DEFAULT NULL,
  `form_id` int unsigned DEFAULT NULL,
  `payment_total` int DEFAULT '0',
  `item_name` varchar(255) DEFAULT NULL,
  `status` varchar(255) DEFAULT 'pending',
  `vendor_customer_id` varchar(255) DEFAULT NULL,
  `vendor_subscription_id` varchar(255) DEFAULT NULL,
  `vendor_plan_id` varchar(255) DEFAULT NULL,
  `vendor_response` longtext,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_fluentform_subscriptions`
--

LOCK TABLES `wp_fluentform_subscriptions` WRITE;
/*!40000 ALTER TABLE `wp_fluentform_subscriptions` DISABLE KEYS */;
INSERT INTO `wp_fluentform_subscriptions` VALUES (1,1,1,1000,'Kcnry Gold','active','cus_kcnryFf01','sub_kcnryFf01','price_kcnryFf01','a:8:{s:2:\"id\";s:12:\"in_kcnryFf01\";s:8:\"customer\";s:13:\"cus_kcnryFf01\";s:14:\"customer_email\";s:{{~n}}:\"{{~email ada}}\";s:13:\"customer_name\";s:{{~n}}:\"{{~first ada adafirst}} {{~last ada adalast}}\";s:14:\"customer_phone\";s:15:\"{{~phone p1 +1 201-555-0142}}\";s:16:\"customer_address\";a:6:{s:5:\"line1\";s:16:\"1 Example Street\";s:5:\"line2\";s:16:\"1 Example Street\";s:4:\"city\";s:12:\"Example City\";s:5:\"state\";s:0:\"\";s:11:\"postal_code\";s:7:\"{{~postcode cb12ab GB CB1 2AB}}\";s:7:\"country\";s:2:\"GB\";}s:17:\"customer_shipping\";a:3:{s:4:\"name\";s:{{~n}}:\"{{~first ada adafirst}} {{~last ada adalast}}\";s:5:\"phone\";s:15:\"{{~phone p1 +1 201-555-0142}}\";s:7:\"address\";a:6:{s:5:\"line1\";s:16:\"1 Example Street\";s:5:\"line2\";s:16:\"1 Example Street\";s:4:\"city\";s:12:\"Example City\";s:5:\"state\";s:0:\"\";s:11:\"postal_code\";s:7:\"{{~postcode cb12ab GB CB1 2AB}}\";s:7:\"country\";s:2:\"GB\";}}s:6:\"status\";s:4:\"paid\";}','2026-12-01 10:00:00','2026-12-01 10:00:00'),(2,1,1,500,'Kcnry Silver','active','','I-KCNRYPPSUB01','P-KCNRYPPPLAN01','a:4:{s:2:\"id\";s:14:\"I-KCNRYPPSUB01\";s:6:\"status\";s:6:\"ACTIVE\";s:7:\"plan_id\";s:15:\"P-KCNRYPPPLAN01\";s:10:\"subscriber\";a:4:{s:13:\"email_address\";s:{{~n}}:\"{{~email ada}}\";s:8:\"payer_id\";s:12:\"KCNRYPAYER02\";s:4:\"name\";a:2:{s:10:\"given_name\";s:{{~n}}:\"{{~first ada adafirst}}\";s:7:\"surname\";s:{{~n}}:\"{{~last ada adalast}}\";}s:16:\"shipping_address\";a:2:{s:4:\"name\";a:1:{s:9:\"full_name\";s:{{~n}}:\"{{~first ada adafirst}} {{~last ada adalast}}\";}s:7:\"address\";a:6:{s:14:\"address_line_1\";s:16:\"1 Example Street\";s:14:\"address_line_2\";s:16:\"1 Example Street\";s:12:\"admin_area_2\";s:12:\"Example City\";s:12:\"admin_area_1\";s:0:\"\";s:11:\"postal_code\";s:7:\"{{~postcode cb12ab GB CB1 2AB}}\";s:12:\"country_code\";s:2:\"GB\";}}}}','2026-12-01 10:00:00','2026-12-01 10:00:00');
/*!40000 ALTER TABLE `wp_fluentform_subscriptions` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_fluentform_transactions`
--

DROP TABLE IF EXISTS `wp_fluentform_transactions`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_fluentform_transactions` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `transaction_hash` varchar(255) DEFAULT NULL,
  `payer_name` varchar(255) DEFAULT NULL,
  `payer_email` varchar(255) DEFAULT NULL,
  `billing_address` varchar(255) DEFAULT NULL,
  `shipping_address` varchar(255) DEFAULT NULL,
  `form_id` int unsigned NOT NULL,
  `user_id` int unsigned DEFAULT NULL,
  `submission_id` int unsigned DEFAULT NULL,
  `subscription_id` int unsigned DEFAULT NULL,
  `transaction_type` varchar(255) DEFAULT 'onetime',
  `payment_method` varchar(255) DEFAULT NULL,
  `card_last_4` int DEFAULT NULL,
  `card_brand` varchar(255) DEFAULT NULL,
  `charge_id` varchar(255) DEFAULT NULL,
  `payment_total` int DEFAULT '1',
  `status` varchar(255) DEFAULT NULL,
  `currency` varchar(255) DEFAULT NULL,
  `payment_mode` varchar(255) DEFAULT NULL,
  `payment_note` longtext,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_fluentform_transactions`
--

LOCK TABLES `wp_fluentform_transactions` WRITE;
/*!40000 ALTER TABLE `wp_fluentform_transactions` DISABLE KEYS */;
INSERT INTO `wp_fluentform_transactions` VALUES (1,{{any 255}},{{author ada adafull 255}},{{email ada 255}},{{any 255}},{{any 255}},1,23,1,NULL,'onetime','stripe','','visa','ch_kcnryFf01',1000,'paid','GBP','live','O:8:\"stdClass\":5:{s:2:\"id\";s:12:\"ch_kcnryFf01\";s:15:\"billing_details\";O:8:\"stdClass\":4:{s:4:\"name\";s:{{~n}}:\"{{~first ada adafirst}} {{~last ada adalast}}\";s:5:\"email\";s:{{~n}}:\"{{~email ada}}\";s:5:\"phone\";s:15:\"{{~phone p1 +1 201-555-0142}}\";s:7:\"address\";O:8:\"stdClass\":6:{s:5:\"line1\";s:16:\"1 Example Street\";s:5:\"line2\";s:16:\"1 Example Street\";s:4:\"city\";s:12:\"Example City\";s:5:\"state\";s:0:\"\";s:11:\"postal_code\";s:7:\"{{~postcode cb12ab GB CB1 2AB}}\";s:7:\"country\";s:2:\"GB\";}}s:22:\"payment_method_details\";O:8:\"stdClass\":1:{s:4:\"card\";O:8:\"stdClass\":5:{s:5:\"brand\";s:4:\"visa\";s:5:\"last4\";s:0:\"\";s:11:\"fingerprint\";s:0:\"\";s:9:\"exp_month\";s:0:\"\";s:8:\"exp_year\";s:0:\"\";}}s:13:\"receipt_email\";s:{{~n}}:\"{{~email ada}}\";s:7:\"charges\";O:8:\"stdClass\":2:{s:6:\"object\";s:4:\"list\";s:4:\"data\";a:1:{i:0;O:8:\"stdClass\":4:{s:2:\"id\";s:12:\"ch_kcnryFf01\";s:15:\"billing_details\";O:8:\"stdClass\":4:{s:4:\"name\";s:{{~n}}:\"{{~first ada adafirst}} {{~last ada adalast}}\";s:5:\"email\";s:{{~n}}:\"{{~email ada}}\";s:5:\"phone\";s:15:\"{{~phone p1 +1 201-555-0142}}\";s:7:\"address\";O:8:\"stdClass\":6:{s:5:\"line1\";s:16:\"1 Example Street\";s:5:\"line2\";s:16:\"1 Example Street\";s:4:\"city\";s:12:\"Example City\";s:5:\"state\";s:0:\"\";s:11:\"postal_code\";s:7:\"{{~postcode cb12ab GB CB1 2AB}}\";s:7:\"country\";s:2:\"GB\";}}s:22:\"payment_method_details\";O:8:\"stdClass\":1:{s:4:\"card\";O:8:\"stdClass\":5:{s:5:\"brand\";s:4:\"visa\";s:5:\"last4\";s:0:\"\";s:11:\"fingerprint\";s:0:\"\";s:9:\"exp_month\";s:0:\"\";s:8:\"exp_year\";s:0:\"\";}}s:13:\"receipt_email\";s:{{~n}}:\"{{~email ada}}\";}}}}','2026-12-01 10:00:00','2026-12-01 10:00:00');
/*!40000 ALTER TABLE `wp_fluentform_transactions` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_gf_addon_feed`
--

DROP TABLE IF EXISTS `wp_gf_addon_feed`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_gf_addon_feed` (
  `id` mediumint unsigned NOT NULL AUTO_INCREMENT,
  `form_id` mediumint unsigned NOT NULL,
  `is_active` tinyint NOT NULL DEFAULT '1',
  `feed_order` mediumint unsigned NOT NULL DEFAULT '0',
  `meta` longtext,
  `addon_slug` varchar(50) DEFAULT NULL,
  `event_type` varchar(20) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_gf_addon_feed`
--

LOCK TABLES `wp_gf_addon_feed` WRITE;
/*!40000 ALTER TABLE `wp_gf_addon_feed` DISABLE KEYS */;
INSERT INTO `wp_gf_addon_feed` VALUES (3,1,1,0,'{\"feedName\":\"Kcnry Mailchimp\",\"mailchimpList\":\"kcnrylist\",\"double_optin\":\"1\"}','gravityformsmailchimp',NULL);
/*!40000 ALTER TABLE `wp_gf_addon_feed` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_gf_addon_payment_callback`
--

DROP TABLE IF EXISTS `wp_gf_addon_payment_callback`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_gf_addon_payment_callback` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `lead_id` int unsigned NOT NULL,
  `addon_slug` varchar(250) NOT NULL,
  `callback_id` varchar(250) DEFAULT NULL,
  `date_created` datetime DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_gf_addon_payment_callback`
--

LOCK TABLES `wp_gf_addon_payment_callback` WRITE;
/*!40000 ALTER TABLE `wp_gf_addon_payment_callback` DISABLE KEYS */;
INSERT INTO `wp_gf_addon_payment_callback` VALUES (1,1,'gravityformsstripe','evt_kcnryGf01','2026-12-01 10:00:00');
/*!40000 ALTER TABLE `wp_gf_addon_payment_callback` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_gf_addon_payment_transaction`
--

DROP TABLE IF EXISTS `wp_gf_addon_payment_transaction`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_gf_addon_payment_transaction` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `lead_id` int unsigned NOT NULL,
  `transaction_type` varchar(30) NOT NULL,
  `transaction_id` varchar(50) DEFAULT NULL,
  `subscription_id` varchar(50) DEFAULT NULL,
  `is_recurring` tinyint NOT NULL DEFAULT '0',
  `amount` decimal(19,2) DEFAULT NULL,
  `date_created` datetime DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_gf_addon_payment_transaction`
--

LOCK TABLES `wp_gf_addon_payment_transaction` WRITE;
/*!40000 ALTER TABLE `wp_gf_addon_payment_transaction` DISABLE KEYS */;
INSERT INTO `wp_gf_addon_payment_transaction` VALUES (1,1,'payment','ch_kcnryGf01',NULL,0,10.00,'2026-12-01 10:00:00');
/*!40000 ALTER TABLE `wp_gf_addon_payment_transaction` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_gf_draft_submissions`
--

DROP TABLE IF EXISTS `wp_gf_draft_submissions`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_gf_draft_submissions` (
  `uuid` char(32) NOT NULL,
  `email` varchar(255) DEFAULT NULL,
  `form_id` mediumint unsigned NOT NULL,
  `date_created` datetime NOT NULL,
  `ip` varchar(45) NOT NULL,
  `source_url` longtext NOT NULL,
  `submission` longtext NOT NULL,
  PRIMARY KEY (`uuid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_gf_draft_submissions`
--

LOCK TABLES `wp_gf_draft_submissions` WRITE;
/*!40000 ALTER TABLE `wp_gf_draft_submissions` DISABLE KEYS */;
INSERT INTO `wp_gf_draft_submissions` VALUES ({{any 32}},{{email ada 255}},1,'2026-11-30 09:00:00',{{ip4 a 45}},'https://kcnry-forms.test/contact/','{\"submitted_values\":{\"1.3\":\"{{~first ada adafirst}}\",\"1.6\":\"{{~last ada adalast}}\",\"3\":\"{{~email ada}}\",\"4\":\"{{~phone p1 +1 201-555-0142}}\",\"2.1\":\"1 Example Street\",\"2.3\":\"Example City\",\"2.6\":\"United Kingdom\",\"5\":\"{{~filler 22}}\",\"11\":\"{{~filler 20}}\",\"12.1\":\"\"},\"partial_entry\":{\"id\":null,\"form_id\":1,\"post_id\":null,\"date_created\":\"2026-11-30 09:00:00\",\"ip\":\"{{~ip4 a}}\",\"source_url\":\"https:\\/\\/kcnry-forms.test\\/contact\\/\",\"user_agent\":\"\",\"created_by\":\"23\",\"currency\":\"GBP\",\"1.3\":\"{{~first ada adafirst}}\",\"1.6\":\"{{~last ada adalast}}\",\"3\":\"{{~email ada}}\"},\"field_values\":\"\",\"page_number\":1,\"files\":[],\"gform_unique_id\":\"kcnry5f2a\"}'),({{any 32}},{{email bea 255}},1,'2026-11-30 11:00:00',{{ip4 c 45}},'https://kcnry-forms.test/contact/','{\"submitted_values\":{\"3\":\"{{~email bea}}\"},\"partial_entry\":{\"id\":null,\"form_id\":1,\"post_id\":null,\"date_created\":\"2026-11-30 11:00:00\",\"ip\":\"{{~ip4 c}}\",\"source_url\":\"https:\\/\\/kcnry-forms.test\\/contact\\/\",\"user_agent\":\"\",\"created_by\":null,\"currency\":\"GBP\",\"3\":\"{{~email bea}}\"},\"field_values\":\"\",\"page_number\":1,\"files\":[],\"gform_unique_id\":\"kcnry5f2b\"}');
/*!40000 ALTER TABLE `wp_gf_draft_submissions` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_gf_entry`
--

DROP TABLE IF EXISTS `wp_gf_entry`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_gf_entry` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `form_id` mediumint unsigned NOT NULL,
  `post_id` bigint unsigned DEFAULT NULL,
  `date_created` datetime NOT NULL,
  `date_updated` datetime DEFAULT NULL,
  `is_starred` tinyint NOT NULL DEFAULT '0',
  `is_read` tinyint NOT NULL DEFAULT '0',
  `ip` varchar(45) NOT NULL,
  `source_url` varchar(200) NOT NULL DEFAULT '',
  `user_agent` varchar(250) NOT NULL DEFAULT '',
  `currency` varchar(5) DEFAULT NULL,
  `payment_status` varchar(15) DEFAULT NULL,
  `payment_date` datetime DEFAULT NULL,
  `payment_amount` decimal(19,2) DEFAULT NULL,
  `payment_method` varchar(30) DEFAULT NULL,
  `transaction_id` varchar(50) DEFAULT NULL,
  `is_fulfilled` tinyint DEFAULT NULL,
  `created_by` bigint unsigned DEFAULT NULL,
  `transaction_type` tinyint DEFAULT NULL,
  `status` varchar(20) NOT NULL DEFAULT 'active',
  `source_id` bigint unsigned DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_gf_entry`
--

LOCK TABLES `wp_gf_entry` WRITE;
/*!40000 ALTER TABLE `wp_gf_entry` DISABLE KEYS */;
INSERT INTO `wp_gf_entry` VALUES (1,1,NULL,'2026-12-01 10:00:00','2026-12-01 10:00:00',0,1,{{ip4 a 45}},'https://kcnry-forms.test/contact/?ref={{~email ref}}','','GBP','Paid','2026-12-01 10:00:00',10.00,'stripe','ch_kcnryGf01',1,23,1,'active',12),(2,1,NULL,'2026-12-01 10:00:00','2026-12-01 10:00:00',0,0,{{ip4 c 45}},'https://kcnry-forms.test/contact/','','GBP',NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,'active',12);
/*!40000 ALTER TABLE `wp_gf_entry` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_gf_entry_meta`
--

DROP TABLE IF EXISTS `wp_gf_entry_meta`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_gf_entry_meta` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `form_id` mediumint unsigned NOT NULL DEFAULT '0',
  `entry_id` bigint unsigned NOT NULL,
  `meta_key` varchar(255) DEFAULT NULL,
  `meta_value` longtext,
  `item_index` varchar(60) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `entry_id` (`entry_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_gf_entry_meta`
--

LOCK TABLES `wp_gf_entry_meta` WRITE;
/*!40000 ALTER TABLE `wp_gf_entry_meta` DISABLE KEYS */;
INSERT INTO `wp_gf_entry_meta` VALUES (1,1,1,'1.3',{{first ada adafirst 4294967295}},''),(2,1,1,'1.6',{{last ada adalast 4294967295}},''),(3,1,1,'2.1','1 Example Street',''),(4,1,1,'2.2','1 Example Street',''),(5,1,1,'2.3','Example City',''),(6,1,1,'2.5',{{postcode cb12ab 4294967295 GB CB1 2AB}},''),(7,1,1,'2.6','United Kingdom',''),(8,1,1,'3',{{email ada 4294967295}},''),(9,1,1,'4',{{phone p1 4294967295 +1 201-555-0142}},''),(10,1,1,'5',{{filler 40 4294967295}},''),(11,1,1,'6',{{file adacv 4294967295 https://kcnry-forms.test/wp-content/uploads/gravity_forms/1-kcnryhash/2026/12/Rcnry-Ada-CV.pdf}},''),(12,1,1,'7','a:1:{i:0;a:2:{s:5:\"Child\";s:18:\"{{~filler 18}}\";s:4:\"Note\";s:25:\"{{~filler 25}}\";}}',''),(13,1,1,'8','2026-12-01',''),(14,1,1,'9','Kcnry Gold',''),(15,1,1,'10.1','1',''),(16,1,1,'10.2','I agree to the kcnry terms',''),(17,1,1,'10.3','1',''),(18,1,1,'11',{{filler 25 4294967295}},''),(19,1,1,'12.1','',''),(20,1,1,'12.4','Visa',''),(21,1,1,'13',{{file adasig 4294967295 rcnry-sig-5f2a.png}},''),(22,1,1,'14','[\"{{~file adaph1 https://kcnry-forms.test/wp-content/uploads/gravity_forms/1-kcnryhash/2026/12/rcnry-photo-1.jpg}}\",\"{{~file adaph2 https://kcnry-forms.test/wp-content/uploads/gravity_forms/1-kcnryhash/2026/12/rcnry-photo-2.jpg}}\"]',''),(23,1,1,'15','2',''),(24,1,1,'userregistration_password','',''),(25,1,1,'submission_data','a:13:{s:10:\"form_title\";s:13:\"Kcnry contact\";s:14:\"payment_amount\";s:5:\"10.00\";s:5:\"email\";s:{{~n}}:\"{{~email ada}}\";s:7:\"address\";s:16:\"1 Example Street\";s:8:\"address2\";s:16:\"1 Example Street\";s:4:\"city\";s:12:\"Example City\";s:5:\"state\";s:0:\"\";s:3:\"zip\";s:7:\"{{~postcode cb12ab GB CB1 2AB}}\";s:7:\"country\";s:2:\"GB\";s:11:\"card_number\";s:0:\"\";s:20:\"card_expiration_date\";a:2:{i:0;s:0:\"\";i:1;s:0:\"\";}s:18:\"card_security_code\";s:0:\"\";s:9:\"card_name\";s:0:\"\";}',''),(26,1,1,'order_data','a:5:{s:2:\"id\";s:14:\"KCNRYPPORDER01\";s:6:\"status\";s:9:\"COMPLETED\";s:5:\"payer\";a:5:{s:4:\"name\";a:2:{s:10:\"given_name\";s:{{~n}}:\"{{~first ada adafirst}}\";s:7:\"surname\";s:{{~n}}:\"{{~last ada adalast}}\";}s:13:\"email_address\";s:{{~n}}:\"{{~email ada}}\";s:8:\"payer_id\";s:12:\"KCNRYPAYER01\";s:5:\"phone\";a:1:{s:12:\"phone_number\";a:1:{s:15:\"national_number\";s:15:\"{{~phone p1 +1 201-555-0142}}\";}}s:7:\"address\";a:6:{s:14:\"address_line_1\";s:16:\"1 Example Street\";s:14:\"address_line_2\";s:16:\"1 Example Street\";s:12:\"admin_area_2\";s:12:\"Example City\";s:12:\"admin_area_1\";s:0:\"\";s:11:\"postal_code\";s:7:\"{{~postcode cb12ab GB CB1 2AB}}\";s:12:\"country_code\";s:2:\"GB\";}}s:14:\"payment_source\";a:1:{s:4:\"card\";a:4:{s:4:\"name\";s:0:\"\";s:11:\"last_digits\";s:0:\"\";s:6:\"expiry\";s:0:\"\";s:5:\"brand\";s:4:\"VISA\";}}s:14:\"purchase_units\";a:1:{i:0;a:2:{s:12:\"reference_id\";s:7:\"default\";s:8:\"shipping\";a:2:{s:4:\"name\";a:1:{s:9:\"full_name\";s:{{~n}}:\"{{~first ada adafirst}} {{~last ada adalast}}\";}s:7:\"address\";a:6:{s:14:\"address_line_1\";s:16:\"1 Example Street\";s:14:\"address_line_2\";s:16:\"1 Example Street\";s:12:\"admin_area_2\";s:12:\"Example City\";s:12:\"admin_area_1\";s:0:\"\";s:11:\"postal_code\";s:7:\"{{~postcode cb12ab GB CB1 2AB}}\";s:12:\"country_code\";s:2:\"GB\";}}}}}',''),(27,1,1,'feed_3_status','a:1:{i:0;a:5:{s:9:\"timestamp\";i:1764580000;s:6:\"status\";s:7:\"success\";s:4:\"code\";s:0:\"\";s:7:\"message\";s:0:\"\";s:4:\"data\";a:0:{}}}',''),(28,1,1,'processed_feeds','a:1:{s:21:\"gravityformsmailchimp\";a:1:{i:0;i:3;}}',''),(29,1,1,'payment_gateway','gravityformsstripe',''),(30,1,1,'stripe_customer_id','cus_kcnryGf01',''),(31,1,1,'payment_element_intent_id','pi_kcnryGf01',''),(32,1,1,{{any 255}},'a:3:{s:4:\"path\";s:{{~n}}:\"{{~file adacv /var/www/html/wp-content/uploads/gravity_forms/1-kcnryhash/2026/12/Rcnry-Ada-CV.pdf}}\";s:3:\"url\";s:{{~n}}:\"{{~file adacv https://kcnry-forms.test/wp-content/uploads/gravity_forms/1-kcnryhash/2026/12/Rcnry-Ada-CV.pdf}}\";s:9:\"file_name\";s:{{~n}}:\"{{~file adacv Rcnry-Ada-CV.pdf}}\";}',''),(33,1,2,'1.3',{{first - beafirst 4294967295}},''),(34,1,2,'1.6',{{last - bealast 4294967295}},''),(35,1,2,'2.1','1 Example Street',''),(36,1,2,'2.3','Example City',''),(37,1,2,'2.4','New York',''),(38,1,2,'2.5',{{postcode nyc 4294967295 US 10001}},''),(39,1,2,'2.6','United States',''),(40,1,2,'3',{{email bea 4294967295}},''),(41,1,2,'4',{{phone p6 4294967295 (212) 555-0187}},''),(42,1,2,'5',{{filler 38 4294967295}},'');
/*!40000 ALTER TABLE `wp_gf_entry_meta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_gf_entry_notes`
--

DROP TABLE IF EXISTS `wp_gf_entry_notes`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_gf_entry_notes` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `entry_id` int unsigned NOT NULL,
  `user_name` varchar(250) DEFAULT NULL,
  `user_id` bigint DEFAULT NULL,
  `date_created` datetime NOT NULL,
  `value` longtext,
  `note_type` varchar(50) DEFAULT NULL,
  `sub_type` varchar(50) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_gf_entry_notes`
--

LOCK TABLES `wp_gf_entry_notes` WRITE;
/*!40000 ALTER TABLE `wp_gf_entry_notes` DISABLE KEYS */;
INSERT INTO `wp_gf_entry_notes` VALUES (1,1,{{author - gfstaff 250}},1,'2026-12-01 10:00:00',{{filler 40 4294967295}},'user',NULL),(2,1,'Admin Notification (ID: 5a1b2c3d4e5f6)',0,'2026-12-01 10:00:00','WordPress successfully passed the notification email to the sending server. Sent to {{~email gfnote}}','notification','success'),(3,1,'Stripe',0,'2026-12-01 10:00:00','Payment is complete. Amount: £10.00. Transaction Id: ch_kcnryGf01.','success','');
/*!40000 ALTER TABLE `wp_gf_entry_notes` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_gf_form`
--

DROP TABLE IF EXISTS `wp_gf_form`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_gf_form` (
  `id` mediumint unsigned NOT NULL AUTO_INCREMENT,
  `title` varchar(150) NOT NULL,
  `date_created` datetime NOT NULL,
  `date_updated` datetime DEFAULT NULL,
  `is_active` tinyint NOT NULL DEFAULT '1',
  `is_trash` tinyint NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_gf_form`
--

LOCK TABLES `wp_gf_form` WRITE;
/*!40000 ALTER TABLE `wp_gf_form` DISABLE KEYS */;
INSERT INTO `wp_gf_form` VALUES (1,'Kcnry contact','2026-12-01 10:00:00','2026-12-01 10:00:00',1,0);
/*!40000 ALTER TABLE `wp_gf_form` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_gf_form_meta`
--

DROP TABLE IF EXISTS `wp_gf_form_meta`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_gf_form_meta` (
  `form_id` mediumint unsigned NOT NULL,
  `display_meta` longtext,
  `entries_grid_meta` longtext,
  `confirmations` longtext,
  `notifications` longtext,
  PRIMARY KEY (`form_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_gf_form_meta`
--

LOCK TABLES `wp_gf_form_meta` WRITE;
/*!40000 ALTER TABLE `wp_gf_form_meta` DISABLE KEYS */;
INSERT INTO `wp_gf_form_meta` VALUES (1,'{\"title\":\"Kcnry contact\",\"description\":\"\",\"labelPlacement\":\"top_label\",\"id\":1,\"fields\":[{\"type\":\"name\",\"id\":1,\"label\":\"Name\",\"nameFormat\":\"advanced\",\"inputs\":[{\"id\":\"1.3\",\"label\":\"First\"},{\"id\":\"1.6\",\"label\":\"Last\"}]},{\"type\":\"address\",\"id\":2,\"label\":\"Address\",\"inputs\":[{\"id\":\"2.1\",\"label\":\"Street Address\"},{\"id\":\"2.2\",\"label\":\"Address Line 2\"},{\"id\":\"2.3\",\"label\":\"City\"},{\"id\":\"2.4\",\"label\":\"State\"},{\"id\":\"2.5\",\"label\":\"ZIP\"},{\"id\":\"2.6\",\"label\":\"Country\"}]},{\"type\":\"email\",\"id\":3,\"label\":\"Email\"},{\"type\":\"phone\",\"id\":4,\"label\":\"Phone\",\"phoneFormat\":\"international\"},{\"type\":\"textarea\",\"id\":5,\"label\":\"Message\"},{\"type\":\"fileupload\",\"id\":6,\"label\":\"CV\",\"multipleFiles\":false},{\"type\":\"list\",\"id\":7,\"label\":\"Children\",\"enableColumns\":true,\"choices\":[{\"text\":\"Child\",\"value\":\"Child\"},{\"text\":\"Note\",\"value\":\"Note\"}]},{\"type\":\"date\",\"id\":8,\"label\":\"Date\"},{\"type\":\"select\",\"id\":9,\"label\":\"Plan\",\"choices\":[{\"text\":\"Kcnry Gold\",\"value\":\"Kcnry Gold\"},{\"text\":\"Kcnry Silver\",\"value\":\"Kcnry Silver\"}]},{\"type\":\"consent\",\"id\":10,\"label\":\"Consent\",\"inputs\":[{\"id\":\"10.1\"},{\"id\":\"10.2\"},{\"id\":\"10.3\"}]},{\"type\":\"hidden\",\"id\":11,\"label\":\"Campaign\"},{\"type\":\"creditcard\",\"id\":12,\"label\":\"Card\",\"inputs\":[{\"id\":\"12.1\"},{\"id\":\"12.4\"}]},{\"type\":\"signature\",\"id\":13,\"label\":\"Signature\"},{\"type\":\"fileupload\",\"id\":14,\"label\":\"Photos\",\"multipleFiles\":true},{\"type\":\"number\",\"id\":15,\"label\":\"Seats\"}],\"version\":\"3.2.3.1\",\"personalData\":{\"preventIP\":false}}',NULL,'{\"5a1b2c3d4e5f7\":{\"id\":\"5a1b2c3d4e5f7\",\"name\":\"Default Confirmation\",\"isDefault\":true,\"type\":\"message\",\"message\":\"Thanks {Name (First):1.3}! Questions? Write to {{~email gfhelp}}.\",\"url\":\"\",\"pageId\":\"\",\"queryString\":\"email={Email:3}\"}}','{\"5a1b2c3d4e5f6\":{\"id\":\"5a1b2c3d4e5f6\",\"isActive\":true,\"name\":\"Admin Notification\",\"event\":\"form_submission\",\"to\":\"{{~email gfto}}, {admin_email}\",\"toType\":\"email\",\"toEmail\":\"{{~email gfto}}, {admin_email}\",\"from\":\"{{~email gffromaddr}}\",\"fromName\":\"{{~author gffrom}}\",\"replyTo\":\"{{~email gfreply}}\",\"cc\":\"{{~email gfcc}}\",\"bcc\":\"{{~email gfbcc}}\",\"subject\":\"New submission from {Name (First):1.3}\",\"message\":\"{all_fields}\",\"routing\":[{\"fieldId\":\"9\",\"operator\":\"is\",\"value\":\"Kcnry Gold\",\"email\":\"{{~email gfroute}}\"}]},\"5a1b2c3d4e5f8\":{\"id\":\"5a1b2c3d4e5f8\",\"isActive\":true,\"name\":\"User Notification\",\"event\":\"form_submission\",\"to\":\"3\",\"toType\":\"field\",\"toField\":\"3\",\"from\":\"{admin_email}\",\"fromName\":\"\",\"replyTo\":\"{Email:3}\",\"cc\":\"\",\"bcc\":\"\",\"subject\":\"Thanks, {Name (First):1.3}\",\"message\":\"{all_fields}\"}}');
/*!40000 ALTER TABLE `wp_gf_form_meta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_gf_form_revisions`
--

DROP TABLE IF EXISTS `wp_gf_form_revisions`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_gf_form_revisions` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `form_id` mediumint unsigned NOT NULL,
  `display_meta` longtext,
  `date_created` datetime NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_gf_form_revisions`
--

LOCK TABLES `wp_gf_form_revisions` WRITE;
/*!40000 ALTER TABLE `wp_gf_form_revisions` DISABLE KEYS */;
INSERT INTO `wp_gf_form_revisions` VALUES (1,1,'{\"title\":\"Kcnry contact\",\"id\":1,\"fields\":[{\"type\":\"consent\",\"id\":10,\"label\":\"Consent\",\"description\":\"Questions: {{~email legal}}\"}]}','2026-12-01 10:00:00');
/*!40000 ALTER TABLE `wp_gf_form_revisions` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_gf_form_view`
--

DROP TABLE IF EXISTS `wp_gf_form_view`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_gf_form_view` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `form_id` mediumint unsigned NOT NULL,
  `date_created` datetime NOT NULL,
  `ip` char(15) DEFAULT NULL,
  `count` mediumint unsigned NOT NULL DEFAULT '1',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_gf_form_view`
--

LOCK TABLES `wp_gf_form_view` WRITE;
/*!40000 ALTER TABLE `wp_gf_form_view` DISABLE KEYS */;
INSERT INTO `wp_gf_form_view` VALUES (1,1,'2026-12-01 10:00:00','',12);
/*!40000 ALTER TABLE `wp_gf_form_view` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_gf_rest_api_keys`
--

DROP TABLE IF EXISTS `wp_gf_rest_api_keys`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_gf_rest_api_keys` (
  `key_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL,
  `description` varchar(200) DEFAULT NULL,
  `permissions` varchar(10) NOT NULL,
  `consumer_key` char(64) NOT NULL,
  `consumer_secret` char(43) NOT NULL,
  `nonces` longtext,
  `truncated_key` char(7) NOT NULL,
  `last_access` datetime DEFAULT NULL,
  PRIMARY KEY (`key_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_gf_rest_api_keys`
--

LOCK TABLES `wp_gf_rest_api_keys` WRITE;
/*!40000 ALTER TABLE `wp_gf_rest_api_keys` DISABLE KEYS */;
INSERT INTO `wp_gf_rest_api_keys` VALUES (1,1,'Kcnry ERP key','read','','','',{{any 7}},'2026-12-01 10:00:00');
/*!40000 ALTER TABLE `wp_gf_rest_api_keys` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_nf3_action_meta`
--

DROP TABLE IF EXISTS `wp_nf3_action_meta`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_nf3_action_meta` (
  `id` int NOT NULL AUTO_INCREMENT,
  `parent_id` int NOT NULL,
  `key` longtext NOT NULL,
  `value` longtext,
  `meta_key` longtext,
  `meta_value` longtext,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_nf3_action_meta`
--

LOCK TABLES `wp_nf3_action_meta` WRITE;
/*!40000 ALTER TABLE `wp_nf3_action_meta` DISABLE KEYS */;
INSERT INTO `wp_nf3_action_meta` VALUES (1,1,'to','{{~email nfto}},{wp:admin_email}','to','{{~email nfto}},{wp:admin_email}'),(2,1,'reply_to',{{email nfreply 4294967295}},'reply_to',{{email nfreply 4294967295}}),(3,1,'from_name',{{author - nffrom 4294967295}},'from_name',{{author - nffrom 4294967295}}),(4,1,'from_address',{{email nffrom 4294967295}},'from_address',{{email nffrom 4294967295}}),(5,1,'cc',{{email nfcc 4294967295}},'cc',{{email nfcc 4294967295}}),(6,1,'bcc','{{~email nfbcc}},{field:email_1}','bcc','{{~email nfbcc}},{field:email_1}'),(7,1,'email_subject','Kcnry submission from {field:firstname_1}','email_subject','Kcnry submission from {field:firstname_1}'),(8,1,'email_message','{fields_table}','email_message','{fields_table}');
/*!40000 ALTER TABLE `wp_nf3_action_meta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_nf3_actions`
--

DROP TABLE IF EXISTS `wp_nf3_actions`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_nf3_actions` (
  `id` int NOT NULL AUTO_INCREMENT,
  `title` longtext,
  `key` longtext,
  `type` longtext,
  `active` tinyint DEFAULT '1',
  `parent_id` int NOT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` datetime DEFAULT NULL,
  `label` longtext,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_nf3_actions`
--

LOCK TABLES `wp_nf3_actions` WRITE;
/*!40000 ALTER TABLE `wp_nf3_actions` DISABLE KEYS */;
INSERT INTO `wp_nf3_actions` VALUES (1,'Email Notification','email_1','email',1,1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Email Notification');
/*!40000 ALTER TABLE `wp_nf3_actions` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_nf3_chunks`
--

DROP TABLE IF EXISTS `wp_nf3_chunks`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_nf3_chunks` (
  `id` int NOT NULL AUTO_INCREMENT,
  `name` varchar(200) NOT NULL,
  `value` longtext,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_nf3_chunks`
--

LOCK TABLES `wp_nf3_chunks` WRITE;
/*!40000 ALTER TABLE `wp_nf3_chunks` DISABLE KEYS */;
INSERT INTO `wp_nf3_chunks` VALUES (1,'nf_form_1_publishing_0','{\"actions\":[{\"type\":\"email\",\"to\":\"{{~email nfchunk}},{wp:admin_email}\",\"reply_to\":\"{{~email nfreply}}\",\"from_name\":\"{{~author nffrom}}\",\"from_address\":\"{{~email nffrom}}\",\"cc\":\"{{~email nfcc}}\",\"bcc\":\"{{~email nfbcc}},{field:email_1}\"}]}');
/*!40000 ALTER TABLE `wp_nf3_chunks` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_nf3_field_meta`
--

DROP TABLE IF EXISTS `wp_nf3_field_meta`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_nf3_field_meta` (
  `id` int NOT NULL AUTO_INCREMENT,
  `parent_id` int NOT NULL,
  `key` longtext NOT NULL,
  `value` longtext,
  `meta_key` longtext,
  `meta_value` longtext,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_nf3_field_meta`
--

LOCK TABLES `wp_nf3_field_meta` WRITE;
/*!40000 ALTER TABLE `wp_nf3_field_meta` DISABLE KEYS */;
INSERT INTO `wp_nf3_field_meta` VALUES (1,15,'fields','a:2:{i:0;a:3:{s:2:\"id\";s:4:\"15.1\";s:4:\"type\";s:9:\"firstname\";s:5:\"label\";s:10:\"Child name\";}i:1;a:3:{s:2:\"id\";s:4:\"15.2\";s:4:\"type\";s:7:\"textbox\";s:5:\"label\";s:10:\"Child note\";}}','fields','a:2:{i:0;a:3:{s:2:\"id\";s:4:\"15.1\";s:4:\"type\";s:9:\"firstname\";s:5:\"label\";s:10:\"Child name\";}i:1;a:3:{s:2:\"id\";s:4:\"15.2\";s:4:\"type\";s:7:\"textbox\";s:5:\"label\";s:10:\"Child note\";}}'),(2,9,'placeholder','kcnry@example.test','placeholder','kcnry@example.test'),(3,18,'options','a:1:{i:0;a:2:{s:5:\"label\";s:10:\"Kcnry Gold\";s:5:\"value\";s:10:\"kcnry-gold\";}}','options','a:1:{i:0;a:2:{s:5:\"label\";s:10:\"Kcnry Gold\";s:5:\"value\";s:10:\"kcnry-gold\";}}');
/*!40000 ALTER TABLE `wp_nf3_field_meta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_nf3_fields`
--

DROP TABLE IF EXISTS `wp_nf3_fields`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_nf3_fields` (
  `id` int NOT NULL AUTO_INCREMENT,
  `label` longtext,
  `key` longtext,
  `type` longtext,
  `parent_id` int NOT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` datetime DEFAULT NULL,
  `field_label` longtext,
  `field_key` longtext,
  `order` int DEFAULT NULL,
  `required` bit(1) DEFAULT NULL,
  `default_value` longtext,
  `label_pos` varchar(15) DEFAULT NULL,
  `personally_identifiable` bit(1) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_nf3_fields`
--

LOCK TABLES `wp_nf3_fields` WRITE;
/*!40000 ALTER TABLE `wp_nf3_fields` DISABLE KEYS */;
INSERT INTO `wp_nf3_fields` VALUES (7,'First Name','firstname_1','firstname',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','First Name','firstname_1',0,0,'','above',0),(8,'Last Name','lastname_1','lastname',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Last Name','lastname_1',1,0,'','above',0),(9,'Email','email_1','email',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Email','email_1',2,0,'','above',0),(10,'Phone','phone_1','phone',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Phone','phone_1',3,0,'','above',0),(11,'Address','address_1','address',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Address','address_1',4,0,'','above',0),(12,'City','city_1','city',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','City','city_1',5,0,'','above',0),(13,'Zip','zip_1','zip',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Zip','zip_1',6,0,'','above',0),(14,'Message','textarea_1','textarea',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Message','textarea_1',7,0,'','above',0),(15,'Children','repeater_1','repeater',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Children','repeater_1',8,0,'','above',0),(16,'Signature','signature_1','signature',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Signature','signature_1',9,0,'','above',0),(17,'Upload','file_upload_1','file_upload',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Upload','file_upload_1',10,0,'','above',0),(18,'Plan','listselect_1','listselect',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Plan','listselect_1',11,0,'','above',0),(19,'Date','date_1','date',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Date','date_1',12,0,'','above',0),(20,'Ref','hidden_1','hidden',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Ref','hidden_1',13,0,'','above',0),(21,'Address 2','address2_1','address2',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Address 2','address2_1',14,0,'','above',0),(22,'Card','creditcard_1','creditcard',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Card','creditcard_1',15,0,'','above',0),(23,'Card number','creditcardnumber_1','creditcardnumber',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Card number','creditcardnumber_1',16,0,'','above',0),(24,'CVC','creditcardcvc_1','creditcardcvc',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','CVC','creditcardcvc_1',17,0,'','above',0),(25,'Expiry','creditcardexpiration_1','creditcardexpiration',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Expiry','creditcardexpiration_1',18,0,'','above',0),(26,'Name on card','creditcardfullname_1','creditcardfullname',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Name on card','creditcardfullname_1',19,0,'','above',0),(27,'Card zip','creditcardzip_1','creditcardzip',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Card zip','creditcardzip_1',20,0,'','above',0),(28,'Password','password_1','password',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Password','password_1',21,0,'','above',0),(29,'Confirm password','passwordconfirm_1','passwordconfirm',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Confirm password','passwordconfirm_1',22,0,'','above',0),(30,'reCAPTCHA','recaptcha_1','recaptcha',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','reCAPTCHA','recaptcha_1',23,0,'','above',0),(31,'reCAPTCHA v3','recaptcha_v3_1','recaptcha_v3',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','reCAPTCHA v3','recaptcha_v3_1',24,0,'','above',0),(32,'hCaptcha','hcaptcha_1','hcaptcha',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','hCaptcha','hcaptcha_1',25,0,'','above',0),(33,'Turnstile','turnstile_1','turnstile',1,'2026-12-01 10:00:00','2026-12-01 10:00:00','Turnstile','turnstile_1',26,0,'','above',0);
/*!40000 ALTER TABLE `wp_nf3_fields` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_nf3_form_meta`
--

DROP TABLE IF EXISTS `wp_nf3_form_meta`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_nf3_form_meta` (
  `id` int NOT NULL AUTO_INCREMENT,
  `parent_id` int NOT NULL,
  `key` longtext NOT NULL,
  `value` longtext,
  `meta_key` longtext,
  `meta_value` longtext,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_nf3_form_meta`
--

LOCK TABLES `wp_nf3_form_meta` WRITE;
/*!40000 ALTER TABLE `wp_nf3_form_meta` DISABLE KEYS */;
INSERT INTO `wp_nf3_form_meta` VALUES (1,1,'title','Kcnry NF form','title','Kcnry NF form'),(2,1,'seq_num','2','seq_num','2');
/*!40000 ALTER TABLE `wp_nf3_form_meta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_nf3_forms`
--

DROP TABLE IF EXISTS `wp_nf3_forms`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_nf3_forms` (
  `id` int NOT NULL AUTO_INCREMENT,
  `title` longtext,
  `key` longtext,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` datetime DEFAULT NULL,
  `views` int DEFAULT NULL,
  `subs` int DEFAULT NULL,
  `form_title` longtext,
  `default_label_pos` varchar(15) DEFAULT NULL,
  `show_title` bit(1) DEFAULT NULL,
  `clear_complete` bit(1) DEFAULT NULL,
  `hide_complete` bit(1) DEFAULT NULL,
  `logged_in` bit(1) DEFAULT NULL,
  `seq_num` int DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_nf3_forms`
--

LOCK TABLES `wp_nf3_forms` WRITE;
/*!40000 ALTER TABLE `wp_nf3_forms` DISABLE KEYS */;
INSERT INTO `wp_nf3_forms` VALUES (1,'Kcnry NF form','kcnry_nf','2026-12-01 10:00:00','2026-12-01 10:00:00',10,1,'Kcnry NF form','above',1,1,1,0,2);
/*!40000 ALTER TABLE `wp_nf3_forms` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_nf3_upgrades`
--

DROP TABLE IF EXISTS `wp_nf3_upgrades`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_nf3_upgrades` (
  `id` int NOT NULL,
  `cache` longtext,
  `stage` int NOT NULL DEFAULT '0',
  `maintenance` bit(1) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_nf3_upgrades`
--

LOCK TABLES `wp_nf3_upgrades` WRITE;
/*!40000 ALTER TABLE `wp_nf3_upgrades` DISABLE KEYS */;
INSERT INTO `wp_nf3_upgrades` VALUES (1,'a:2:{s:8:\"settings\";a:1:{s:5:\"title\";s:13:\"Kcnry NF form\";}s:7:\"actions\";a:1:{i:0;s:{{~n}}:\"a:7:{s:4:\"type\";s:5:\"email\";s:2:\"to\";s:{{~n}}:\"{{~email nfold}}\";s:8:\"reply_to\";s:{{~n}}:\"{{~email nfreply}}\";s:9:\"from_name\";s:{{~n}}:\"{{~author nffrom}}\";s:12:\"from_address\";s:{{~n}}:\"{{~email nffrom}}\";s:2:\"cc\";s:{{~n}}:\"{{~email nfcc}}\";s:3:\"bcc\";s:{{~n}}:\"{{~email nfbcc}},{field:email_1}\";}\";}}',2,0);
/*!40000 ALTER TABLE `wp_nf3_upgrades` ENABLE KEYS */;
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
INSERT INTO `wp_options` VALUES (1,'siteurl','https://kcnry-forms.test','on'),(2,'rg_gforms_key','','on'),(3,'gf_site_key','kcnry-gf-site-key','on'),(4,'gf_site_secret','','on'),(5,'gform_installation_wizard_license_key','','on'),(6,'rg_gforms_captcha_public_key','kcnry-gf-captcha-public','on'),(7,'rg_gforms_captcha_private_key','','on'),(8,'gravityformsaddon_gravityformsrecaptcha_settings','a:4:{s:11:\"site_key_v2\";s:17:\"kcnry-site-key-v2\";s:13:\"secret_key_v2\";s:0:\"\";s:11:\"site_key_v3\";s:17:\"kcnry-site-key-v3\";s:13:\"secret_key_v3\";s:0:\"\";}','on'),(9,'gravityformsaddon_gravityformswebapi_settings','a:3:{s:7:\"enabled\";s:1:\"1\";s:10:\"public_key\";s:19:\"kcnry-webapi-public\";s:11:\"private_key\";s:0:\"\";}','on'),(10,'gravityformsaddon_gravityformsstripe_settings','a:9:{s:8:\"api_mode\";s:4:\"live\";s:20:\"live_publishable_key\";s:{{~n}}:\"{{~any}}\";s:15:\"live_secret_key\";s:0:\"\";s:20:\"test_publishable_key\";s:{{~n}}:\"{{~any}}\";s:15:\"test_secret_key\";s:0:\"\";s:19:\"live_signing_secret\";s:0:\"\";s:19:\"test_signing_secret\";s:0:\"\";s:15:\"live_auth_token\";a:2:{s:14:\"stripe_user_id\";s:{{~n}}:\"{{~any}}\";s:13:\"refresh_token\";s:0:\"\";}s:15:\"test_auth_token\";a:2:{s:14:\"stripe_user_id\";s:{{~n}}:\"{{~any}}\";s:13:\"refresh_token\";s:0:\"\";}}','on'),(11,'gravityformsaddon_gravityformsmailchimp_settings','a:3:{s:12:\"access_token\";s:0:\"\";s:6:\"apiKey\";s:0:\"\";s:13:\"server_prefix\";s:3:\"us1\";}','on'),(12,'gf_mailchimp_settings','a:1:{s:6:\"apiKey\";s:0:\"\";}','on'),(13,'gravityformsaddon_gravityformsppcp_settings','','on'),(14,'wpforms_license','a:3:{s:3:\"key\";s:0:\"\";s:4:\"type\";s:3:\"pro\";s:10:\"is_expired\";b:0;}','on'),(15,'wpforms_license_key_hash','','on'),(16,'wpforms_product_events_license','','on'),(17,'wpforms_crypto_secret_key','','on'),(18,'wpforms_connect','','on'),(19,'wpforms_connect_token','','on'),(20,'wpforms_settings','a:16:{s:14:\"recaptcha-type\";s:2:\"v2\";s:18:\"recaptcha-site-key\";s:23:\"kcnry-wp-recaptcha-site\";s:20:\"recaptcha-secret-key\";s:0:\"\";s:19:\"hcaptcha-secret-key\";s:0:\"\";s:20:\"turnstile-secret-key\";s:0:\"\";s:27:\"stripe-live-publishable-key\";s:{{~n}}:\"{{~any}}\";s:22:\"stripe-live-secret-key\";s:0:\"\";s:22:\"stripe-test-secret-key\";s:0:\"\";s:27:\"stripe-webhooks-secret-live\";s:0:\"\";s:27:\"stripe-webhooks-secret-test\";s:0:\"\";s:27:\"square-webhooks-secret-live\";s:0:\"\";s:30:\"square-webhooks-secret-sandbox\";s:0:\"\";s:33:\"geolocation-google-places-api-key\";s:0:\"\";s:38:\"geolocation-mapbox-search-access-token\";s:0:\"\";s:26:\"email-summaries-recipients\";s:{{~n}}:\"{{~email wpsum}}, {{~email wpsum2}}\";s:26:\"email-summaries-from-email\";s:{{~n}}:\"{{~email wpfrom}}\";}','on'),(21,'wpforms_stripe_connections','a:1:{s:4:\"live\";a:3:{s:12:\"access_token\";s:0:\"\";s:13:\"refresh_token\";s:0:\"\";s:10:\"account_id\";s:14:\"acct_kcnryWp01\";}}','on'),(22,'wpforms_square_connections','a:1:{s:10:\"production\";a:4:{s:12:\"access_token\";s:0:\"\";s:13:\"refresh_token\";s:0:\"\";s:9:\"client_id\";s:19:\"kcnry-square-client\";s:11:\"merchant_id\";s:15:\"KCNRYSQMERCHANT\";}}','on'),(23,'wpforms_paypal_commerce_connections','a:1:{s:4:\"live\";a:7:{s:12:\"access_token\";s:0:\"\";s:12:\"client_token\";s:0:\"\";s:16:\"sdk_client_token\";s:0:\"\";s:6:\"secret\";s:0:\"\";s:13:\"refresh_token\";s:0:\"\";s:9:\"client_id\";s:15:\"kcnry-pp-client\";s:11:\"merchant_id\";s:15:\"KCNRYPPMERCHANT\";}}','on'),(24,'wpforms_providers','a:3:{s:4:\"drip\";a:1:{s:11:\"kcnrydrip01\";a:3:{s:9:\"api_token\";s:0:\"\";s:5:\"label\";s:10:\"Kcnry Drip\";s:4:\"date\";i:1764580000;}}s:11:\"mailchimpv3\";a:1:{s:9:\"kcnrymc01\";a:3:{s:7:\"api_key\";s:0:\"\";s:5:\"label\";s:8:\"Kcnry MC\";s:4:\"date\";i:1764580000;}}s:19:\"constant-contact-v3\";a:1:{s:9:\"kcnrycc01\";a:5:{s:12:\"access_token\";s:0:\"\";s:13:\"refresh_token\";s:0:\"\";s:5:\"email\";s:{{~n}}:\"{{~email provider}}\";s:5:\"label\";s:8:\"Kcnry CC\";s:4:\"date\";i:1764580000;}}}','on'),(25,'wpforms_lite_connect','a:2:{s:4:\"site\";a:2:{s:3:\"key\";s:0:\"\";s:5:\"nonce\";s:0:\"\";}s:12:\"access_token\";s:0:\"\";}','on'),(26,'wpforms_lite_connect_staging','a:2:{s:4:\"site\";a:2:{s:3:\"key\";s:0:\"\";s:5:\"nonce\";s:0:\"\";}s:12:\"access_token\";s:0:\"\";}','on'),(27,'wpcf7','a:7:{s:7:\"version\";s:5:\"6.2.6\";s:9:\"recaptcha\";a:1:{s:20:\"kcnry-recaptcha-site\";s:0:\"\";}s:9:\"turnstile\";a:1:{s:20:\"kcnry-turnstile-site\";s:0:\"\";}s:10:\"sendinblue\";a:1:{s:7:\"api_key\";s:0:\"\";}s:6:\"stripe\";a:1:{s:8:\"api_keys\";a:2:{s:11:\"publishable\";s:{{~n}}:\"{{~any}}\";s:6:\"secret\";s:0:\"\";}}s:16:\"constant_contact\";a:4:{s:9:\"client_id\";s:0:\"\";s:13:\"client_secret\";s:0:\"\";s:12:\"access_token\";s:0:\"\";s:13:\"refresh_token\";s:0:\"\";}s:13:\"bulk_validate\";a:4:{s:9:\"timestamp\";i:1764580000;s:7:\"version\";s:5:\"6.2.6\";s:11:\"count_valid\";i:1;s:13:\"count_invalid\";i:0;}}','on'),(28,'_fluentform_reCaptcha_details','a:3:{s:7:\"siteKey\";s:23:\"kcnry-ff-recaptcha-site\";s:9:\"secretKey\";s:0:\"\";s:11:\"api_version\";s:2:\"v2\";}','on'),(29,'_fluentform_hCaptcha_details','a:2:{s:7:\"siteKey\";s:22:\"kcnry-ff-hcaptcha-site\";s:9:\"secretKey\";s:0:\"\";}','on'),(30,'_fluentform_turnstile_details','a:2:{s:7:\"siteKey\";s:23:\"kcnry-ff-turnstile-site\";s:9:\"secretKey\";s:0:\"\";}','on'),(31,'_fluentform_mailchimp_details','a:2:{s:6:\"apiKey\";s:0:\"\";s:6:\"status\";b:1;}','on'),(32,'_fluentform_openai_settings','','on'),(33,'_fluentform_cleantalk_details','a:2:{s:9:\"accessKey\";s:0:\"\";s:6:\"status\";b:1;}','on'),(34,'_fluentform_email_report_summary','a:1:{s:17:\"custom_recipients\";s:{{~n}}:\"{{~email ffreport}}, {wp.admin_email}\";}','on'),(35,'_fluentform_telegram_settings','a:3:{s:9:\"bot_token\";s:0:\"\";s:7:\"chat_id\";s:10:\"kcnry-chat\";s:6:\"status\";b:1;}','on'),(36,'fluentform_payment_settings_mollie','a:4:{s:9:\"is_active\";s:3:\"yes\";s:12:\"payment_mode\";s:4:\"live\";s:12:\"live_api_key\";s:0:\"\";s:12:\"test_api_key\";s:0:\"\";}','on'),(37,'_fluentform_encryption_key','','on'),(38,'_fluentform_security_salt','','on'),(39,'fluentform_stripe_webhook_secret','','on'),(40,'_fluentform_global_form_settings','a:2:{s:6:\"layout\";a:1:{s:14:\"labelPlacement\";s:3:\"top\";}s:4:\"misc\";a:2:{s:12:\"geo_provider\";s:9:\"ipinfo.io\";s:18:\"geo_provider_token\";s:0:\"\";}}','on'),(41,'fluentform_payment_settings_stripe','a:7:{s:9:\"is_active\";s:3:\"yes\";s:12:\"payment_mode\";s:4:\"live\";s:20:\"live_publishable_key\";s:{{~n}}:\"{{~any}}\";s:15:\"live_secret_key\";s:0:\"\";s:20:\"test_publishable_key\";s:{{~n}}:\"{{~any}}\";s:15:\"test_secret_key\";s:0:\"\";s:15:\"live_account_id\";s:14:\"acct_kcnryFf01\";}','on'),(42,'fluentform_payment_settings_paypal','a:3:{s:9:\"is_active\";s:3:\"yes\";s:12:\"paypal_email\";s:{{~n}}:\"{{~email adapp}}\";s:13:\"client_secret\";s:0:\"\";}','on'),(43,'_fluentform_activecampaign_settings','a:3:{s:6:\"apiUrl\";s:26:\"https://kcnry.api-us1.test\";s:6:\"apiKey\";s:0:\"\";s:6:\"status\";b:1;}','on'),(44,'_ff_fluentform_pro_license_key','','on'),(45,'_ff_fluentform_pro_license_status_checking','a:4:{s:6:\"status\";s:5:\"valid\";s:13:\"customer_name\";s:{{~n}}:\"{{~author fflicensee}}\";s:14:\"customer_email\";s:{{~n}}:\"{{~email fflicense}}\";s:7:\"expires\";s:19:\"2027-12-01 00:00:00\";}','on'),(46,'ninja_forms_settings','a:7:{s:18:\"recaptcha_site_key\";s:23:\"kcnry-nf-recaptcha-site\";s:20:\"recaptcha_secret_key\";s:0:\"\";s:22:\"recaptcha_secret_key_3\";s:0:\"\";s:19:\"hcaptcha_secret_key\";s:0:\"\";s:20:\"turnstile_secret_key\";s:0:\"\";s:30:\"ninja-forms-mail-chimp_license\";s:0:\"\";s:19:\"delete_on_uninstall\";i:0;}','on'),(47,'nf_paypal_connect','a:2:{s:10:\"credential\";s:0:\"\";s:11:\"merchant_id\";s:15:\"KCNRYNFMERCHANT\";}','on'),(48,'_wp_session_kcnry01','','off'),(49,'_wp_session_expires_kcnry01','1764600000','off');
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
  KEY `post_id` (`post_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_postmeta`
--

LOCK TABLES `wp_postmeta` WRITE;
/*!40000 ALTER TABLE `wp_postmeta` DISABLE KEYS */;
INSERT INTO `wp_postmeta` VALUES (1001,300,'_form','<label> Your name\n    [text* your-name autocomplete:name] </label>\n\n<label> First name\n    [text your-first autocomplete:given-name] </label>\n\n<label> Last name\n    [text your-last autocomplete:family-name] </label>\n\n<label> Your email\n    [email* your-email autocomplete:email] </label>\n\n<label> Phone\n    [tel your.phone] </label>\n\n<label> Subject\n    [text* your-subject] </label>\n\n<label> Your message (optional)\n    [textarea your-message] </label>\n\n<label> CV\n    [file your-file] </label>\n\n<label> Topic\n    [select your-topic \"Kcnry billing\" \"Kcnry other\"] </label>\n\n[acceptance your-consent] Kcnry terms [/acceptance]\n\n<label> Date\n    [date your-date] </label>\n\n[hidden your-ref]\n\n[submit \"Submit\"]'),(1002,300,'_mail','a:9:{s:6:\"active\";b:1;s:7:\"subject\";s:30:\"[_site_title] \"[your-subject]\"\";s:6:\"sender\";s:{{~n}}:\"[_site_title] <{{~email cf7sender}}>\";s:9:\"recipient\";s:{{~n}}:\"{{~email cf7to}}, [_site_admin_email]\";s:4:\"body\";s:70:\"From: [your-name] [your-email]\nSubject: [your-subject]\n\n[your-message]\";s:18:\"additional_headers\";s:{{~n}}:\"Reply-To: [your-email]\nCc: {{~email cf7cc}}\nBcc: {{~email cf7bcc}}\";s:11:\"attachments\";s:0:\"\";s:8:\"use_html\";b:0;s:13:\"exclude_blank\";b:0;}'),(1003,300,'_mail_2','a:9:{s:6:\"active\";b:0;s:7:\"subject\";s:30:\"[_site_title] \"[your-subject]\"\";s:6:\"sender\";s:{{~n}}:\"[_site_title] <{{~email cf7sender2}}>\";s:9:\"recipient\";s:{{~n}}:\"[your-email], {{~email cf7to2}}\";s:4:\"body\";s:39:\"Thanks for your message:\n[your-message]\";s:18:\"additional_headers\";s:{{~n}}:\"Reply-To: {{~email cf7reply}}\";s:11:\"attachments\";s:0:\"\";s:8:\"use_html\";b:0;s:13:\"exclude_blank\";b:0;}'),(1004,300,'_messages','a:2:{s:12:\"mail_sent_ok\";s:45:\"Thank you for your message. It has been sent.\";s:12:\"mail_sent_ng\";s:47:\"There was an error trying to send your message.\";}'),(1005,300,'_additional_settings','flamingo_email: \"[your-email]\"\nflamingo_name: \"[your-name]\"\nflamingo_subject: \"[your-subject]\"'),(1006,300,'_locale','en_GB'),(1007,300,'_hash','kcnry0cf70hash0300'),(1008,310,'_subject',{{filler 29 4294967295}}),(1009,310,'_from','{{~first ada adafirst}} {{~last ada adalast}} <{{~email ada}}>'),(1010,310,'_from_name',{{author ada adafull 4294967295}}),(1011,310,'_from_email',{{email ada 4294967295}}),(1012,310,'_field_your-name',{{author ada adafull 4294967295}}),(1013,310,'_field_your-first',{{first ada adafirst 4294967295}}),(1014,310,'_field_your-last',{{last ada adalast 4294967295}}),(1015,310,'_field_your-email',{{email ada 4294967295}}),(1016,310,'_field_yourphone',{{phone p1 4294967295 +1 201-555-0142}}),(1017,310,'_field_your-subject',{{filler 29 4294967295}}),(1018,310,'_field_your-message',{{filler 39 4294967295}}),(1019,310,'_field_your-file',{{file cf7letter 4294967295 Rcnry-Ada-Letter.pdf}}),(1020,310,'_field_your-topic','Kcnry billing'),(1021,310,'_field_your-consent','1'),(1022,310,'_field_your-date','2026-12-01'),(1023,310,'_field_your-ref',{{filler 24 4294967295}}),(1024,310,'_fields','a:12:{s:9:\"your-name\";N;s:10:\"your-first\";N;s:9:\"your-last\";N;s:10:\"your-email\";N;s:10:\"your.phone\";N;s:12:\"your-subject\";N;s:12:\"your-message\";N;s:9:\"your-file\";N;s:10:\"your-topic\";N;s:12:\"your-consent\";N;s:9:\"your-date\";N;s:8:\"your-ref\";N;}'),(1025,310,'_meta','a:17:{s:9:\"remote_ip\";s:{{~n}}:\"{{~ip4 a}}\";s:11:\"remote_port\";s:5:\"54321\";s:10:\"user_agent\";s:0:\"\";s:3:\"url\";s:33:\"https://kcnry-forms.test/contact/\";s:8:\"unit_tag\";s:17:\"wpcf7-f300-p12-o1\";s:7:\"post_id\";s:2:\"12\";s:9:\"post_name\";s:7:\"contact\";s:10:\"post_title\";s:7:\"Contact\";s:8:\"post_url\";s:33:\"https://kcnry-forms.test/contact/\";s:11:\"post_author\";s:{{~n}}:\"{{~author pageauthor}}\";s:17:\"post_author_email\";s:{{~n}}:\"{{~email admin}}\";s:10:\"site_title\";s:11:\"Kcnry Forms\";s:8:\"site_url\";s:24:\"https://kcnry-forms.test\";s:16:\"site_admin_email\";s:{{~n}}:\"{{~email siteadmin}}\";s:10:\"user_login\";s:{{~n}}:\"{{~login ada}}\";s:10:\"user_email\";s:{{~n}}:\"{{~email ada}}\";s:17:\"user_display_name\";s:{{~n}}:\"{{~author adadisplay}}\";}'),(1026,310,'_akismet',''),(1027,310,'_submission_status','mail_sent'),(1028,310,'_hash','kcnry0inbound0hash0310'),(1029,320,'_email',{{email ada 4294967295}}),(1030,320,'_name',{{author ada adafull 4294967295}}),(1031,320,'_props','a:3:{s:10:\"first_name\";s:{{~n}}:\"{{~first ada adafirst}}\";s:9:\"last_name\";s:{{~n}}:\"{{~last ada adalast}}\";s:4:\"name\";s:{{~n}}:\"{{~first ada adafirst}} {{~last ada adalast}}\";}'),(1032,320,'_last_contacted','2026-12-01 10:00:00'),(1033,400,'_form_id','1'),(1034,400,'_seq_num','1'),(1035,400,'_field_7',{{first ada adafirst 4294967295}}),(1036,400,'_field_8',{{last ada adalast 4294967295}}),(1037,400,'_field_9',{{email ada 4294967295}}),(1038,400,'_field_10',{{phone p1 4294967295 +1 201-555-0142}}),(1039,400,'_field_11','1 Example Street'),(1040,400,'_field_12','Example City'),(1041,400,'_field_13',{{postcode cb12abnone 4294967295 - CB1 2AB}}),(1042,400,'_field_14',{{filler 24 4294967295}}),(1043,400,'_field_15','a:2:{s:6:\"15.1_0\";a:2:{s:2:\"id\";s:6:\"15.1_0\";s:5:\"value\";s:{{~n}}:\"{{~first zoefirst}}\";}s:6:\"15.2_0\";a:2:{s:2:\"id\";s:6:\"15.2_0\";s:5:\"value\";s:19:\"{{~filler 19}}\";}}'),(1044,400,'_field_16',''),(1045,400,'_field_17',{{filler 77 4294967295}}),(1046,400,'_field_18','kcnry-gold'),(1047,400,'_field_19','12/01/2026'),(1048,400,'_field_20',{{filler 16 4294967295}}),(1049,400,'_field_21','1 Example Street'),(1050,400,'_field_22',''),(1051,400,'_field_23',''),(1052,400,'_field_24',''),(1053,400,'_field_25',''),(1054,400,'_field_26',''),(1055,400,'_field_27',''),(1056,400,'_field_28',''),(1057,400,'_field_29',''),(1058,400,'_field_30',''),(1059,400,'_field_31',''),(1060,400,'_field_32',''),(1061,400,'_field_33',''),(1062,400,'paypal_order_id','KCNRYNFPP01'),(1063,400,'paypal_transaction_id','KCNRYNFTX01'),(1064,400,'paypal_status','COMPLETED'),(1065,12,'_field_kcnry_color','kcnry blue');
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
  PRIMARY KEY (`ID`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_posts`
--

LOCK TABLES `wp_posts` WRITE;
/*!40000 ALTER TABLE `wp_posts` DISABLE KEYS */;
INSERT INTO `wp_posts` VALUES (12,1,'2026-12-01 10:00:00','2026-12-01 10:00:00','[contact-form-7 id=\"300\"]','Contact','','publish','closed','closed','','contact','','','2026-12-01 10:00:00','2026-12-01 10:00:00','',0,'https://kcnry-forms.test/?post_type=page&p=12',0,'page','',0),(100,1,'2026-12-01 10:00:00','2026-12-01 10:00:00','{\"fields\":{\"1\":{\"id\":\"1\",\"type\":\"name\",\"label\":\"Name\",\"format\":\"first-last\"},\"2\":{\"id\":\"2\",\"type\":\"email\",\"label\":\"Email\"},\"3\":{\"id\":\"3\",\"type\":\"phone\",\"label\":\"Phone\"}},\"id\":\"100\",\"field_id\":17,\"settings\":{\"form_title\":\"Kcnry contact\",\"notifications\":{\"1\":{\"notification_name\":\"Default Notification\",\"email\":\"{{~email wpto}}, {admin_email}\",\"subject\":\"New Entry: Kcnry contact\",\"sender_name\":\"{{~author wpfrom}}\",\"sender_address\":\"{{~email wpsender}}\",\"replyto\":\"{field_id=\\\"2\\\"}\",\"carboncopy\":\"{{~email wpcc}}\",\"message\":\"{all_fields}\"},\"2\":{\"notification_name\":\"Copy to the submitter\",\"email\":\"{field_id=\\\"2\\\"}\",\"subject\":\"Your entry\",\"sender_name\":\"\",\"sender_address\":\"{admin_email}\",\"replyto\":\"{{~email wpreply}}\",\"carboncopy\":\"\",\"message\":\"{all_fields}\"}},\"confirmations\":{\"1\":{\"type\":\"message\",\"message\":\"<p>Thanks, we will reply soon.<\\/p>\"}}},\"meta\":{\"template\":\"blank\"}}','Kcnry contact','','publish','closed','closed','','kcnry-contact','','','2026-12-01 10:00:00','2026-12-01 10:00:00','',0,'https://kcnry-forms.test/?post_type=wpforms&p=100',0,'wpforms','',0),(110,1,'2026-12-01 10:00:00','2026-12-01 10:00:00','{\"fields\":{\"1\":{\"id\":\"1\",\"type\":\"email\",\"label\":\"Email\"}},\"id\":\"110\",\"field_id\":2,\"settings\":{\"form_title\":\"Kcnry template\",\"notifications\":{\"1\":{\"notification_name\":\"Default Notification\",\"email\":\"{{~email wptplto}}, {admin_email}\",\"subject\":\"New Entry: Kcnry template\",\"sender_name\":\"{{~author wptplfrom}}\",\"sender_address\":\"{{~email wptplsender}}\",\"replyto\":\"{{~email wptplreply}}\",\"carboncopy\":\"{{~email wptplcc}}\",\"message\":\"{all_fields}\"}}},\"meta\":{\"template\":\"kcnry-template\"}}','Kcnry template','','publish','closed','closed','','kcnry-template','','','2026-12-01 10:00:00','2026-12-01 10:00:00','',0,'https://kcnry-forms.test/?post_type=wpforms-template&p=110',0,'wpforms-template','',0),(300,1,'2026-12-01 10:00:00','2026-12-01 10:00:00','<label> Your name\n    [text* your-name autocomplete:name] </label>\n\n<label> First name\n    [text your-first autocomplete:given-name] </label>\n\n<label> Last name\n    [text your-last autocomplete:family-name] </label>\n\n<label> Your email\n    [email* your-email autocomplete:email] </label>\n\n<label> Phone\n    [tel your.phone] </label>\n\n<label> Subject\n    [text* your-subject] </label>\n\n<label> Your message (optional)\n    [textarea your-message] </label>\n\n<label> CV\n    [file your-file] </label>\n\n<label> Topic\n    [select your-topic \"Kcnry billing\" \"Kcnry other\"] </label>\n\n[acceptance your-consent] Kcnry terms [/acceptance]\n\n<label> Date\n    [date your-date] </label>\n\n[hidden your-ref]\n\n[submit \"Submit\"]\n1\n[_site_title] \"[your-subject]\"\n[_site_title] <{{~email cf7sender}}>\n{{~email cf7to}}, [_site_admin_email]\nFrom: [your-name] [your-email]\nSubject: [your-subject]\n\n[your-message]\nReply-To: [your-email]\nCc: {{~email cf7cc}}\nBcc: {{~email cf7bcc}}\n\n\n\n\n[_site_title] \"[your-subject]\"\n[_site_title] <{{~email cf7sender2}}>\n[your-email], {{~email cf7to2}}\nThanks for your message:\n[your-message]\nReply-To: {{~email cf7reply}}\n\n\n\nThank you for your message. It has been sent.\nThere was an error trying to send your message.\nflamingo_email: \"[your-email]\"\nflamingo_name: \"[your-name]\"\nflamingo_subject: \"[your-subject]\"','Kcnry contact form','','publish','closed','closed','','kcnry-contact-form','','','2026-12-01 10:00:00','2026-12-01 10:00:00','',0,'https://kcnry-forms.test/?post_type=wpcf7_contact_form&p=300',0,'wpcf7_contact_form','',0),(310,23,'2026-12-01 10:00:00','2026-12-01 10:00:00',{{filler 114 4294967295}},{{filler 29 65535}},'','publish','closed','closed','','','','','2026-12-01 10:00:00','2026-12-01 10:00:00','',0,'https://kcnry-forms.test/?post_type=flamingo_inbound&p=310',0,'flamingo_inbound','',0),(320,0,'2026-12-01 10:00:00','2026-12-01 10:00:00','{{~email ada}}\n{{~first ada adafirst}} {{~last ada adalast}}',{{email ada 65535}},'','publish','closed','closed','',{{any 200}},'','','2026-12-01 10:00:00','2026-12-01 10:00:00','',0,'https://kcnry-forms.test/?post_type=flamingo_contact&p=320',0,'flamingo_contact','',0),(400,23,'2026-12-01 10:00:00','2026-12-01 10:00:00','','','','publish','closed','closed','','400','','','2026-12-01 10:00:00','2026-12-01 10:00:00','',0,'https://kcnry-forms.test/?post_type=nf_sub&p=400',0,'nf_sub','',0);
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
  PRIMARY KEY (`umeta_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_usermeta`
--

LOCK TABLES `wp_usermeta` WRITE;
/*!40000 ALTER TABLE `wp_usermeta` DISABLE KEYS */;
INSERT INTO `wp_usermeta` VALUES (3001,1,'nickname',{{nick admin nickadmin 4294967295}}),(3002,1,'first_name',{{first admin adminfirst 4294967295}}),(3003,1,'last_name',{{last admin adminlast 4294967295}}),(3004,1,'wp_capabilities','a:1:{s:13:\"administrator\";b:1;}'),(3005,23,'nickname',{{nick ada nickada 4294967295}}),(3006,23,'first_name',{{first ada adafirst 4294967295}}),(3007,23,'last_name',{{last ada adalast 4294967295}}),(3008,23,'wp_capabilities','a:1:{s:10:\"subscriber\";b:1;}');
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
INSERT INTO `wp_users` VALUES (1,{{login admin 60}},{{pass 255}},{{slug admin 50}},{{email admin 100}},'','2020-01-02 03:04:05','',0,{{name admin 250}}),(23,{{login ada 60}},{{pass 255}},{{slug ada 50}},{{email ada 100}},'','2026-10-15 08:00:00','',0,{{name ada 250}});
/*!40000 ALTER TABLE `wp_users` ENABLE KEYS */;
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
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_order_addresses`
--

LOCK TABLES `wp_wc_order_addresses` WRITE;
/*!40000 ALTER TABLE `wp_wc_order_addresses` DISABLE KEYS */;
INSERT INTO `wp_wc_order_addresses` VALUES (1,101,'billing',{{first ada adafirst 65535}},{{last ada adalast 65535}},'','1 Example Street','1 Example Street','Example City','',{{postcode cb12ab 65535 GB CB1 2AB}},'GB',{{email ada 320}},{{phone p1 100 +1 201-555-0142}});
/*!40000 ALTER TABLE `wp_wc_order_addresses` ENABLE KEYS */;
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
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wc_orders`
--

LOCK TABLES `wp_wc_orders` WRITE;
/*!40000 ALTER TABLE `wp_wc_orders` DISABLE KEYS */;
INSERT INTO `wp_wc_orders` VALUES (101,'wc-processing','GBP','shop_order',0.00000000,10.00000000,23,{{email ada 320}},'2026-12-01 10:00:00','2026-12-01 10:00:00',0,'bacs','Direct bank transfer','',{{ip4 a 100}},'','');
/*!40000 ALTER TABLE `wp_wc_orders` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wpforms_entries`
--

DROP TABLE IF EXISTS `wp_wpforms_entries`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wpforms_entries` (
  `entry_id` bigint NOT NULL AUTO_INCREMENT,
  `form_id` bigint NOT NULL,
  `post_id` bigint NOT NULL,
  `user_id` bigint NOT NULL,
  `status` varchar(20) NOT NULL,
  `type` varchar(255) NOT NULL,
  `viewed` tinyint(1) DEFAULT '0',
  `starred` tinyint(1) DEFAULT '0',
  `fields` longtext NOT NULL,
  `meta` longtext NOT NULL,
  `date` datetime NOT NULL,
  `date_modified` datetime NOT NULL,
  `ip_address` varchar(128) NOT NULL,
  `user_agent` varchar(256) NOT NULL,
  `user_uuid` varchar(36) NOT NULL,
  `notes_count` bigint DEFAULT '0',
  PRIMARY KEY (`entry_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wpforms_entries`
--

LOCK TABLES `wp_wpforms_entries` WRITE;
/*!40000 ALTER TABLE `wp_wpforms_entries` DISABLE KEYS */;
INSERT INTO `wp_wpforms_entries` VALUES (1,100,12,23,'','',1,0,'{\"1\":{\"name\":\"Name\",\"value\":\"{{~first ada adafirst}} {{~last ada adalast}}\",\"id\":1,\"type\":\"name\",\"first\":\"{{~first ada adafirst}}\",\"middle\":\"\",\"last\":\"{{~last ada adalast}}\"},\"2\":{\"name\":\"Email\",\"value\":\"{{~email ada}}\",\"id\":2,\"type\":\"email\"},\"3\":{\"name\":\"Phone\",\"value\":\"{{~phone p1 +1 201-555-0142}}\",\"id\":3,\"type\":\"phone\"},\"4\":{\"name\":\"Address\",\"value\":\"{{~filler 65}}\",\"id\":4,\"type\":\"address\",\"address1\":\"1 Example Street\",\"address2\":\"1 Example Street\",\"city\":\"Example City\",\"state\":\"\",\"postal\":\"{{~postcode cb12ab GB CB1 2AB}}\",\"country\":\"GB\"},\"5\":{\"name\":\"Caf\\u00e9 message\",\"value\":\"{{~filler 31}}\",\"id\":5,\"type\":\"textarea\"},\"6\":{\"name\":\"CV\",\"value\":\"{{~file wpcv https://kcnry-forms.test/wp-content/uploads/wpforms/100-kcnryhash/rcnry-ada-cv-67b6d7f9cacf5b3f71714bae64529a31.pdf}}\",\"file\":\"{{~file wpcv rcnry-ada-cv-67b6d7f9cacf5b3f71714bae64529a31.pdf}}\",\"file_original\":\"{{~file wpcvo Rcnry Ada CV.pdf}}\",\"file_user_name\":\"{{~file wpcvo Rcnry Ada CV.pdf}}\",\"ext\":\"pdf\",\"attachment_id\":0,\"protection_hash\":\"\",\"id\":6,\"type\":\"file-upload\"},\"7\":{\"name\":\"Photos\",\"value\":\"{{~file wpph1 https://kcnry-forms.test/wp-content/uploads/wpforms/100-kcnryhash/rcnry-photo-one-5f2a1c.jpg}}\\n{{~file wpph2 https://kcnry-forms.test/wp-content/uploads/wpforms/100-kcnryhash/rcnry-photo-two-5f2a1d.jpg}}\",\"value_raw\":[{\"value\":\"{{~file wpph1 https://kcnry-forms.test/wp-content/uploads/wpforms/100-kcnryhash/rcnry-photo-one-5f2a1c.jpg}}\",\"file\":\"{{~file wpph1 rcnry-photo-one-5f2a1c.jpg}}\",\"file_original\":\"{{~file wpph1o Rcnry photo one.jpg}}\",\"file_user_name\":\"{{~file wpph1o Rcnry photo one.jpg}}\",\"ext\":\"jpg\",\"attachment_id\":0,\"protection_hash\":\"\"},{\"value\":\"{{~file wpph2 https://kcnry-forms.test/wp-content/uploads/wpforms/100-kcnryhash/rcnry-photo-two-5f2a1d.jpg}}\",\"file\":\"{{~file wpph2 rcnry-photo-two-5f2a1d.jpg}}\",\"file_original\":\"{{~file wpph2o Rcnry photo two.jpg}}\",\"file_user_name\":\"{{~file wpph2o Rcnry photo two.jpg}}\",\"ext\":\"jpg\",\"attachment_id\":0,\"protection_hash\":\"\"}],\"id\":7,\"type\":\"file-upload\"},\"8\":{\"name\":\"Password\",\"value\":\"\",\"id\":8,\"type\":\"password\"},\"9\":{\"name\":\"Plan\",\"value\":\"Kcnry Gold\",\"value_raw\":\"kcnry-gold\",\"id\":9,\"type\":\"select\"},\"10\":{\"name\":\"Date\",\"value\":\"12\\/01\\/2026\",\"date\":\"12\\/01\\/2026\",\"time\":\"\",\"unix\":1764547200,\"id\":10,\"type\":\"date-time\"},\"11\":{\"name\":\"Card\",\"value\":\"\",\"id\":11,\"type\":\"credit-card\"},\"12\":{\"name\":\"Ref\",\"value\":\"{{~filler 21}}\",\"id\":12,\"type\":\"hidden\"},\"13\":{\"name\":\"Signature\",\"value\":\"{{~filler 92}}\",\"id\":13,\"type\":\"signature\"},\"14\":{\"name\":\"Seats\",\"value\":\"3\",\"id\":14,\"type\":\"number\"},\"15\":{\"name\":\"Rating\",\"value\":\"5\",\"id\":15,\"type\":\"rating\"},\"16\":{\"name\":\"Emergency contact\",\"value\":\"{{~first evefirst}} {{~last evelast}}\",\"id\":16,\"type\":\"name\",\"first\":\"{{~first evefirst}}\",\"middle\":\"\",\"last\":\"{{~last evelast}}\"},\"17\":{\"name\":\"Company\",\"value\":\"{{~filler 19}}\",\"id\":17,\"type\":\"text\"},\"18\":{\"name\":\"About you\",\"value\":\"{{~filler 26}}\",\"id\":18,\"type\":\"richtext\"},\"19\":{\"name\":\"Stripe card\",\"value\":\"\",\"id\":19,\"type\":\"stripe-credit-card\"}}','','2026-12-01 10:00:00','2026-12-01 10:00:00',{{ip4 a 128}},'','',1);
/*!40000 ALTER TABLE `wp_wpforms_entries` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wpforms_entry_fields`
--

DROP TABLE IF EXISTS `wp_wpforms_entry_fields`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wpforms_entry_fields` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `entry_id` bigint NOT NULL,
  `form_id` bigint NOT NULL,
  `field_id` int NOT NULL,
  `value` longtext NOT NULL,
  `date` datetime NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wpforms_entry_fields`
--

LOCK TABLES `wp_wpforms_entry_fields` WRITE;
/*!40000 ALTER TABLE `wp_wpforms_entry_fields` DISABLE KEYS */;
INSERT INTO `wp_wpforms_entry_fields` VALUES (1,1,100,1,{{author ada adafull 4294967295}},'2026-12-01 10:00:00'),(2,1,100,2,{{email ada 4294967295}},'2026-12-01 10:00:00'),(3,1,100,3,{{phone p1 4294967295 +1 201-555-0142}},'2026-12-01 10:00:00'),(4,1,100,4,{{filler 65 4294967295}},'2026-12-01 10:00:00'),(5,1,100,5,{{filler 31 4294967295}},'2026-12-01 10:00:00'),(6,1,100,6,{{file wpcv 4294967295 https://kcnry-forms.test/wp-content/uploads/wpforms/100-kcnryhash/rcnry-ada-cv-67b6d7f9cacf5b3f71714bae64529a31.pdf}},'2026-12-01 10:00:00'),(7,1,100,7,'{{~file wpph1 https://kcnry-forms.test/wp-content/uploads/wpforms/100-kcnryhash/rcnry-photo-one-5f2a1c.jpg}}\n{{~file wpph2 https://kcnry-forms.test/wp-content/uploads/wpforms/100-kcnryhash/rcnry-photo-two-5f2a1d.jpg}}','2026-12-01 10:00:00'),(8,1,100,8,'','2026-12-01 10:00:00'),(9,1,100,9,'Kcnry Gold','2026-12-01 10:00:00'),(10,1,100,10,'12/01/2026','2026-12-01 10:00:00'),(11,1,100,11,'','2026-12-01 10:00:00'),(12,1,100,12,{{filler 21 4294967295}},'2026-12-01 10:00:00'),(13,1,100,13,{{filler 92 4294967295}},'2026-12-01 10:00:00'),(14,1,100,14,'3','2026-12-01 10:00:00'),(15,1,100,15,'5','2026-12-01 10:00:00'),(16,1,100,16,'{{~first evefirst}} {{~last evelast}}','2026-12-01 10:00:00'),(17,1,100,17,{{filler 19 4294967295}},'2026-12-01 10:00:00'),(18,1,100,18,{{filler 26 4294967295}},'2026-12-01 10:00:00'),(19,1,100,19,'','2026-12-01 10:00:00'),(20,1,100,99,{{filler 34 4294967295}},'2026-12-01 10:00:00');
/*!40000 ALTER TABLE `wp_wpforms_entry_fields` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wpforms_entry_meta`
--

DROP TABLE IF EXISTS `wp_wpforms_entry_meta`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wpforms_entry_meta` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `entry_id` bigint NOT NULL,
  `form_id` bigint NOT NULL,
  `user_id` bigint NOT NULL,
  `status` varchar(255) NOT NULL,
  `type` varchar(255) NOT NULL,
  `data` longtext NOT NULL,
  `date` datetime NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wpforms_entry_meta`
--

LOCK TABLES `wp_wpforms_entry_meta` WRITE;
/*!40000 ALTER TABLE `wp_wpforms_entry_meta` DISABLE KEYS */;
INSERT INTO `wp_wpforms_entry_meta` VALUES (1,1,100,1,'','note',{{filler 38 4294967295}},'2026-12-01 10:00:00'),(2,1,100,0,'','log','Kcnry entry viewed','2026-12-01 10:00:00'),(3,1,100,0,'','page_url','https://kcnry-forms.test/contact/','2026-12-01 10:00:00'),(4,1,100,0,'','url_referer','https://kcnry-search.test/','2026-12-01 10:00:00');
/*!40000 ALTER TABLE `wp_wpforms_entry_meta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wpforms_file_restrictions`
--

DROP TABLE IF EXISTS `wp_wpforms_file_restrictions`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wpforms_file_restrictions` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `form_id` bigint NOT NULL,
  `field_id` bigint NOT NULL,
  `password` varchar(255) NOT NULL,
  `rules` longtext NOT NULL,
  PRIMARY KEY (`id`),
  KEY `form_id` (`form_id`),
  KEY `field_id` (`field_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wpforms_file_restrictions`
--

LOCK TABLES `wp_wpforms_file_restrictions` WRITE;
/*!40000 ALTER TABLE `wp_wpforms_file_restrictions` DISABLE KEYS */;
INSERT INTO `wp_wpforms_file_restrictions` VALUES (1,100,6,'','a:1:{s:23:\"user_roles_restrictions\";a:1:{i:0;s:13:\"administrator\";}}');
/*!40000 ALTER TABLE `wp_wpforms_file_restrictions` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wpforms_logs`
--

DROP TABLE IF EXISTS `wp_wpforms_logs`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wpforms_logs` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `title` varchar(255) NOT NULL,
  `message` longtext NOT NULL,
  `types` varchar(255) NOT NULL,
  `create_at` datetime NOT NULL,
  `form_id` bigint,
  `entry_id` bigint,
  `user_id` bigint,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wpforms_logs`
--

LOCK TABLES `wp_wpforms_logs` WRITE;
/*!40000 ALTER TABLE `wp_wpforms_logs` DISABLE KEYS */;
INSERT INTO `wp_wpforms_logs` VALUES (1,'Kcnry spam entry','','spam','2026-12-01 10:00:00',100,1,0);
/*!40000 ALTER TABLE `wp_wpforms_logs` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wpforms_payment_meta`
--

DROP TABLE IF EXISTS `wp_wpforms_payment_meta`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wpforms_payment_meta` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `payment_id` bigint NOT NULL,
  `meta_key` varchar(255),
  `meta_value` longtext,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wpforms_payment_meta`
--

LOCK TABLES `wp_wpforms_payment_meta` WRITE;
/*!40000 ALTER TABLE `wp_wpforms_payment_meta` DISABLE KEYS */;
INSERT INTO `wp_wpforms_payment_meta` VALUES (1,1,'customer_name',{{author ada adafull 4294967295}}),(2,1,'customer_email',{{email ada 4294967295}}),(3,1,'credit_card_name',''),(4,1,'credit_card_last4',''),(5,1,'credit_card_expires',''),(6,1,'credit_card_method','card'),(7,1,'method_type','card'),(8,1,'fields','{\"1\":{\"name\":\"Name\",\"value\":\"{{~first ada adafirst}} {{~last ada adalast}}\",\"id\":1,\"type\":\"name\",\"first\":\"{{~first ada adafirst}}\",\"middle\":\"\",\"last\":\"{{~last ada adalast}}\"},\"2\":{\"name\":\"Email\",\"value\":\"{{~email ada}}\",\"id\":2,\"type\":\"email\"},\"3\":{\"name\":\"Phone\",\"value\":\"{{~phone p1 +1 201-555-0142}}\",\"id\":3,\"type\":\"phone\"},\"8\":{\"name\":\"Password\",\"value\":\"\",\"id\":8,\"type\":\"password\"},\"17\":{\"name\":\"Company\",\"value\":\"{{~filler 19}}\",\"id\":17,\"type\":\"text\"}}'),(9,1,'ip_address',{{ip4 a 4294967295}}),(10,1,'user_agent',''),(11,1,'user_uuid',''),(12,1,'user_id','23'),(13,1,'coupon_id','0'),(14,1,'log','[{\"value\":\"Kcnry payment completed\",\"date\":\"2026-12-01 10:00:00\"}]'),(15,2,'payer_email',{{email ada 4294967295}}),(16,2,'payer_name',{{author ada adafull 4294967295}}),(17,2,'paypal_email',{{email adapp 4294967295}}),(18,2,'venmo_username',{{any 4294967295}}),(19,2,'country_code','GB'),(20,2,'paypal_order_id','KCNRYPPWP02');
/*!40000 ALTER TABLE `wp_wpforms_payment_meta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wpforms_payments`
--

DROP TABLE IF EXISTS `wp_wpforms_payments`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wpforms_payments` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `form_id` bigint NOT NULL,
  `status` varchar(10) NOT NULL,
  `subtotal_amount` decimal(26,8) NOT NULL,
  `discount_amount` decimal(26,8) NOT NULL,
  `total_amount` decimal(26,8) NOT NULL,
  `currency` varchar(3) NOT NULL,
  `entry_id` bigint NOT NULL,
  `gateway` varchar(20) NOT NULL,
  `type` varchar(12) NOT NULL,
  `mode` varchar(4) NOT NULL,
  `transaction_id` varchar(40) NOT NULL,
  `customer_id` varchar(40) NOT NULL,
  `subscription_id` varchar(40) NOT NULL,
  `subscription_status` varchar(10) NOT NULL,
  `title` varchar(255) NOT NULL,
  `date_created_gmt` datetime NOT NULL,
  `date_updated_gmt` datetime NOT NULL,
  `is_published` tinyint NOT NULL DEFAULT '1',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wpforms_payments`
--

LOCK TABLES `wp_wpforms_payments` WRITE;
/*!40000 ALTER TABLE `wp_wpforms_payments` DISABLE KEYS */;
INSERT INTO `wp_wpforms_payments` VALUES (1,100,'completed',10.00000000,0.00000000,10.00000000,'GBP',1,'stripe','one-time','live','pi_kcnryWp01','cus_kcnryWp01','','',{{author ada adafull 255}},'2026-12-01 10:00:00','2026-12-01 10:00:00',1),(2,100,'completed',5.00000000,0.00000000,5.00000000,'GBP',1,'paypal_commerce','one-time','live','KCNRYPPWP02','','','',{{email ada 255}},'2026-12-01 10:00:00','2026-12-01 10:00:00',1);
/*!40000 ALTER TABLE `wp_wpforms_payments` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wpforms_protected_files`
--

DROP TABLE IF EXISTS `wp_wpforms_protected_files`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wpforms_protected_files` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `entry_id` bigint NOT NULL,
  `form_id` bigint NOT NULL,
  `restriction_id` bigint NOT NULL,
  `hash` varchar(64) NOT NULL,
  `file` longtext NOT NULL,
  `last_usage_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  KEY `entry_id` (`entry_id`),
  KEY `form_id` (`form_id`),
  KEY `restriction_id` (`restriction_id`),
  KEY `hash` (`hash`(32))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wpforms_protected_files`
--

LOCK TABLES `wp_wpforms_protected_files` WRITE;
/*!40000 ALTER TABLE `wp_wpforms_protected_files` DISABLE KEYS */;
INSERT INTO `wp_wpforms_protected_files` VALUES (1,1,100,1,'',{{file wpcv 4294967295 rcnry-ada-cv-67b6d7f9cacf5b3f71714bae64529a31.pdf}},'2026-12-01 10:00:00');
/*!40000 ALTER TABLE `wp_wpforms_protected_files` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_wpforms_tasks_meta`
--

DROP TABLE IF EXISTS `wp_wpforms_tasks_meta`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `wp_wpforms_tasks_meta` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `action` varchar(255) NOT NULL,
  `data` longtext NOT NULL,
  `date` datetime NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `wp_wpforms_tasks_meta`
--

LOCK TABLES `wp_wpforms_tasks_meta` WRITE;
/*!40000 ALTER TABLE `wp_wpforms_tasks_meta` DISABLE KEYS */;
INSERT INTO `wp_wpforms_tasks_meta` VALUES (1,'wpforms_process_entry_emails_meta','','2026-12-01 10:00:00');
/*!40000 ALTER TABLE `wp_wpforms_tasks_meta` ENABLE KEYS */;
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
