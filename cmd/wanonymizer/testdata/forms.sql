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
INSERT INTO `wp_2_gf_entry` VALUES (1,1,NULL,'2026-12-01 10:00:00','2026-12-01 10:00:00',0,0,'203.0.113.5','https://kcnry-forms.test/two/','Mozilla/5.0 rcnry-gf2-ua',NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,'active',NULL);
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
INSERT INTO `wp_2_gf_entry_meta` VALUES (1,1,1,'1','Rcnry site two title',''),(2,1,1,'3','Rcnry site two message about the order','');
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
INSERT INTO `wp_ff_scheduled_actions` VALUES (1,'fluentform_mailchimp_feed',1,1,3,'submission_action','pending','a:2:{s:4:\"feed\";a:2:{s:2:\"id\";i:3;s:4:\"name\";s:15:\"Kcnry Mailchimp\";}s:15:\"processedValues\";a:2:{s:5:\"email\";s:19:\"rcnry.ada@mail.test\";s:10:\"first_name\";s:9:\"Rcnry-Ada\";}}','Rcnry processing note for Ada',0,'2026-12-01 10:00:00','2026-12-01 10:00:00');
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
INSERT INTO `wp_fluentform_draft_submissions` VALUES (1,1,'rcnryffdrafthash0001','step_data',1,23,'{\"names\":{\"first_name\":\"Rcnry-Ada\",\"last_name\":\"Rcnry-Lovelace\"},\"email\":\"rcnry.ada@mail.test\",\"phone\":\"+1 201-555-0142\",\"address_1\":{\"address_line_1\":\"12 Rcnry Road\",\"city\":\"Rcnry-Cambridge\",\"country\":\"GB\"},\"description\":\"Rcnry: please call before ten\",\"hidden\":\"Rcnry draft ref\",\"input_text\":\"Rcnry draft answer\",\"password\":\"rcnry-ff-draft-pass\"}','https://kcnry-forms.test/kcnry-contact/','Chrome','desktop','192.0.2.10','2026-12-01 10:00:00','2026-12-01 10:00:00');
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
INSERT INTO `wp_fluentform_entry_details` VALUES (1,1,1,'names','first_name','Rcnry-Ada'),(2,1,1,'names','last_name','Rcnry-Lovelace'),(3,1,1,'email','','rcnry.ada@mail.test'),(4,1,1,'phone','','+1 201-555-0142'),(5,1,1,'address_1','address_line_1','12 Rcnry Road'),(6,1,1,'address_1','address_line_2','Flat Rcnry 3'),(7,1,1,'address_1','city','Rcnry-Cambridge'),(8,1,1,'address_1','zip','CB1 2AB'),(9,1,1,'address_1','country','GB'),(10,1,1,'description','','Rcnry: please call before ten'),(11,1,1,'file-upload','0','https://kcnry-forms.test/wp-content/uploads/fluentform/ff-0a1b2c3d4e5f60718293a4b5c6d7e8f9-ff-Rcnry-Ada-CV.pdf'),(12,1,1,'repeater_field','0','a:2:{i:0;s:13:\"Rcnry-Kid One\";i:1;s:1:\"7\";}'),(13,1,1,'dropdown','','Kcnry Gold'),(14,1,1,'datetime','','2026-12-01'),(15,1,1,'hidden','','Rcnry hidden ref'),(16,1,1,'input_text','','Rcnry nested answer'),(17,1,1,'password','','rcnry-ff-pass-0001');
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
INSERT INTO `wp_fluentform_form_analytics` VALUES (1,1,23,'https://kcnry-forms.test/kcnry-contact/','desktop','Chrome','','GB','192.0.2.10',3,'2026-12-01 10:00:00');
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
INSERT INTO `wp_fluentform_form_meta` VALUES (1,1,'formSettings','{\"confirmation\":{\"redirectTo\":\"samePage\",\"messageToShow\":\"Thanks! Questions? Write to rcnry.ffhelp@mail.test.\"}}'),(2,1,'notifications','{\"name\":\"Admin Notification\",\"sendTo\":{\"type\":\"email\",\"email\":\"rcnry.ffto@mail.test, {wp.admin_email}\",\"field\":\"\",\"routing\":[{\"email\":\"rcnry.ffroute@mail.test\",\"field\":\"dropdown\",\"operator\":\"=\",\"value\":\"Kcnry Gold\"}]},\"fromName\":\"Rcnry Ff Sender\",\"fromEmail\":\"rcnry.fffrom@mail.test\",\"replyTo\":\"rcnry.ffreply@mail.test\",\"bcc\":\"rcnry.ffbcc@mail.test\",\"cc\":\"rcnry.ffcc@mail.test, {inputs.email}\",\"subject\":\"New entry from {inputs.names.first_name}\",\"message\":\"<p>{all_data}<\\/p>\",\"enabled\":true}'),(3,1,'admin_approval_settings','{\"status\":\"yes\",\"auto_approve\":\"no\",\"notification_emails\":\"rcnry.ffapprove@mail.test, {wp.admin_email}\",\"email_subject\":\"Approve an entry of {form_title}\"}'),(4,1,'_payment_settings','{\"currency\":\"GBP\",\"stripe_account_type\":\"custom\",\"stripe_custom_config\":{\"payment_mode\":\"live\",\"publishable_key\":\"kcnry-ffform-publishable\",\"secret_key\":\"sk_live_rcnry-ffform\"}}'),(5,1,'slack','{\"enabled\":true,\"webhook\":\"https:\\/\\/hooks.slack.test\\/services\\/rcnry-ff-hook\"}'),(6,1,'fluentform_webhook_feed','{\"name\":\"Kcnry webhook\",\"request_url\":\"https:\\/\\/hooks.kcnry.test\\/rcnry-ff-webhook\",\"request_method\":\"POST\",\"request_format\":\"json\",\"request_headers\":[{\"key\":\"Authorization\",\"value\":\"Bearer rcnry-ff-webhook-token\"}],\"enabled\":true}'),(7,1,'zapier_feed','{\"name\":\"Kcnry Zapier\",\"url\":\"https:\\/\\/hooks.zapier.test\\/rcnry-ff-zap\",\"enabled\":true}');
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
INSERT INTO `wp_fluentform_logs` VALUES (1,1,'submission_item',1,'EmailNotification','success','Email Notification broadcasted','Email Notification broadcasted to rcnry.ada@mail.test. Subject: Thanks Rcnry-Ada','2026-12-01 10:00:00');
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
INSERT INTO `wp_fluentform_submission_meta` VALUES (1,1,1,'_notes','Rcnry asked for a call back','info',1,'Rcnry Admin Display','2026-12-01 10:00:00','2026-12-01 10:00:00'),(2,1,1,'_entry_uid_hash','rcnryuidhash00000001',NULL,NULL,NULL,'2026-12-01 10:00:00','2026-12-01 10:00:00'),(3,1,1,'stripe_session_id','cs_kcnryFf01',NULL,NULL,NULL,'2026-12-01 10:00:00','2026-12-01 10:00:00'),(4,1,1,'__created_user_id','23',NULL,NULL,NULL,'2026-12-01 10:00:00','2026-12-01 10:00:00');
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
INSERT INTO `wp_fluentform_submissions` VALUES (1,1,1,'{\"__fluent_form_embded_post_id\":\"12\",\"_wp_http_referer\":\"\\/kcnry-contact\\/\",\"names\":{\"first_name\":\"Rcnry-Ada\",\"last_name\":\"Rcnry-Lovelace\"},\"email\":\"rcnry.ada@mail.test\",\"phone\":\"+1 201-555-0142\",\"address_1\":{\"address_line_1\":\"12 Rcnry Road\",\"address_line_2\":\"Flat Rcnry 3\",\"city\":\"Rcnry-Cambridge\",\"state\":\"\",\"zip\":\"CB1 2AB\",\"country\":\"GB\"},\"description\":\"Rcnry: please call before ten\",\"file-upload\":[\"https:\\/\\/kcnry-forms.test\\/wp-content\\/uploads\\/fluentform\\/ff-0a1b2c3d4e5f60718293a4b5c6d7e8f9-ff-Rcnry-Ada-CV.pdf\"],\"repeater_field\":[[\"Rcnry-Kid One\",\"7\"]],\"dropdown\":\"Kcnry Gold\",\"datetime\":\"2026-12-01\",\"hidden\":\"Rcnry hidden ref\",\"password\":\"rcnry-ff-pass-0001\",\"input_text\":\"Rcnry nested answer\",\"g-recaptcha-response\":\"rcnry-captcha-response-0001\",\"h-captcha-response\":\"rcnry-hcaptcha-response-0001\",\"cf-turnstile-response\":\"rcnry-turnstile-response-0001\",\"__stripe_payment_method_id\":\"pm_rcnryFf01\",\"__checkout_billing_address_details\":{\"line1\":\"12 Rcnry Road\",\"line2\":\"Flat Rcnry 3\",\"city\":\"Rcnry-Cambridge\",\"state\":\"\",\"postal_code\":\"CB1 2AB\",\"country\":\"GB\"},\"__stripe_phone\":\"+1 201-555-0142\",\"__stripe_name\":\"Rcnry-Ada Rcnry-Lovelace\",\"__stripe_email\":\"rcnry.ada@mail.test\"}','https://kcnry-forms.test/kcnry-contact/?ref=scnry.ref@scnry-mail.it',23,'read',0,'Chrome','desktop','192.0.2.10',NULL,'GB','paid','stripe','product','GBP',1000,1000,'2026-12-01 10:00:00','2026-12-01 10:00:00');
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
INSERT INTO `wp_fluentform_subscriptions` VALUES (1,1,1,1000,'Kcnry Gold','active','cus_kcnryFf01','sub_kcnryFf01','price_kcnryFf01','a:8:{s:2:\"id\";s:12:\"in_kcnryFf01\";s:8:\"customer\";s:13:\"cus_kcnryFf01\";s:14:\"customer_email\";s:19:\"rcnry.ada@mail.test\";s:13:\"customer_name\";s:24:\"Rcnry-Ada Rcnry-Lovelace\";s:14:\"customer_phone\";s:15:\"+1 201-555-0142\";s:16:\"customer_address\";a:6:{s:5:\"line1\";s:13:\"12 Rcnry Road\";s:5:\"line2\";s:12:\"Flat Rcnry 3\";s:4:\"city\";s:15:\"Rcnry-Cambridge\";s:5:\"state\";s:0:\"\";s:11:\"postal_code\";s:7:\"CB1 2AB\";s:7:\"country\";s:2:\"GB\";}s:17:\"customer_shipping\";a:3:{s:4:\"name\";s:24:\"Rcnry-Ada Rcnry-Lovelace\";s:5:\"phone\";s:15:\"+1 201-555-0142\";s:7:\"address\";a:6:{s:5:\"line1\";s:13:\"12 Rcnry Road\";s:5:\"line2\";s:12:\"Flat Rcnry 3\";s:4:\"city\";s:15:\"Rcnry-Cambridge\";s:5:\"state\";s:0:\"\";s:11:\"postal_code\";s:7:\"CB1 2AB\";s:7:\"country\";s:2:\"GB\";}}s:6:\"status\";s:4:\"paid\";}','2026-12-01 10:00:00','2026-12-01 10:00:00'),(2,1,1,500,'Kcnry Silver','active','','I-KCNRYPPSUB01','P-KCNRYPPPLAN01','a:4:{s:2:\"id\";s:14:\"I-KCNRYPPSUB01\";s:6:\"status\";s:6:\"ACTIVE\";s:7:\"plan_id\";s:15:\"P-KCNRYPPPLAN01\";s:10:\"subscriber\";a:4:{s:13:\"email_address\";s:19:\"rcnry.ada@mail.test\";s:8:\"payer_id\";s:12:\"KCNRYPAYER02\";s:4:\"name\";a:2:{s:10:\"given_name\";s:9:\"Rcnry-Ada\";s:7:\"surname\";s:14:\"Rcnry-Lovelace\";}s:16:\"shipping_address\";a:2:{s:4:\"name\";a:1:{s:9:\"full_name\";s:24:\"Rcnry-Ada Rcnry-Lovelace\";}s:7:\"address\";a:6:{s:14:\"address_line_1\";s:13:\"12 Rcnry Road\";s:14:\"address_line_2\";s:12:\"Flat Rcnry 3\";s:12:\"admin_area_2\";s:15:\"Rcnry-Cambridge\";s:12:\"admin_area_1\";s:0:\"\";s:11:\"postal_code\";s:7:\"CB1 2AB\";s:12:\"country_code\";s:2:\"GB\";}}}}','2026-12-01 10:00:00','2026-12-01 10:00:00');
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
INSERT INTO `wp_fluentform_transactions` VALUES (1,'kcnryffhash0001','Rcnry-Ada Rcnry-Lovelace','rcnry.ada@mail.test','12 Rcnry Road, Flat Rcnry 3, Rcnry-Cambridge, CB1 2AB, GB','12 Rcnry Road, Rcnry-Cambridge, CB1 2AB, GB',1,23,1,NULL,'onetime','stripe','8731','visa','ch_kcnryFf01',1000,'paid','GBP','live','O:8:\"stdClass\":5:{s:2:\"id\";s:12:\"ch_kcnryFf01\";s:15:\"billing_details\";O:8:\"stdClass\":4:{s:4:\"name\";s:24:\"Rcnry-Ada Rcnry-Lovelace\";s:5:\"email\";s:19:\"rcnry.ada@mail.test\";s:5:\"phone\";s:15:\"+1 201-555-0142\";s:7:\"address\";O:8:\"stdClass\":6:{s:5:\"line1\";s:13:\"12 Rcnry Road\";s:5:\"line2\";s:12:\"Flat Rcnry 3\";s:4:\"city\";s:15:\"Rcnry-Cambridge\";s:5:\"state\";s:0:\"\";s:11:\"postal_code\";s:7:\"CB1 2AB\";s:7:\"country\";s:2:\"GB\";}}s:22:\"payment_method_details\";O:8:\"stdClass\":1:{s:4:\"card\";O:8:\"stdClass\":5:{s:5:\"brand\";s:4:\"visa\";s:5:\"last4\";s:4:\"8731\";s:11:\"fingerprint\";s:13:\"rcnryFpFf0001\";s:9:\"exp_month\";s:2:\"12\";s:8:\"exp_year\";s:4:\"2029\";}}s:13:\"receipt_email\";s:19:\"rcnry.ada@mail.test\";s:7:\"charges\";O:8:\"stdClass\":2:{s:6:\"object\";s:4:\"list\";s:4:\"data\";a:1:{i:0;O:8:\"stdClass\":4:{s:2:\"id\";s:12:\"ch_kcnryFf01\";s:15:\"billing_details\";O:8:\"stdClass\":4:{s:4:\"name\";s:24:\"Rcnry-Ada Rcnry-Lovelace\";s:5:\"email\";s:19:\"rcnry.ada@mail.test\";s:5:\"phone\";s:15:\"+1 201-555-0142\";s:7:\"address\";O:8:\"stdClass\":6:{s:5:\"line1\";s:13:\"12 Rcnry Road\";s:5:\"line2\";s:12:\"Flat Rcnry 3\";s:4:\"city\";s:15:\"Rcnry-Cambridge\";s:5:\"state\";s:0:\"\";s:11:\"postal_code\";s:7:\"CB1 2AB\";s:7:\"country\";s:2:\"GB\";}}s:22:\"payment_method_details\";O:8:\"stdClass\":1:{s:4:\"card\";O:8:\"stdClass\":5:{s:5:\"brand\";s:4:\"visa\";s:5:\"last4\";s:4:\"8731\";s:11:\"fingerprint\";s:13:\"rcnryFpFf0001\";s:9:\"exp_month\";s:2:\"12\";s:8:\"exp_year\";s:4:\"2029\";}}s:13:\"receipt_email\";s:19:\"rcnry.ada@mail.test\";}}}}','2026-12-01 10:00:00','2026-12-01 10:00:00');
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
INSERT INTO `wp_gf_draft_submissions` VALUES ('99261fb74423779be949c5f5b018cb85','rcnry.ada@mail.test',1,'2026-11-30 09:00:00','192.0.2.10','https://kcnry-forms.test/contact/','{\"submitted_values\":{\"1.3\":\"Rcnry-Ada\",\"1.6\":\"Rcnry-Lovelace\",\"3\":\"rcnry.ada@mail.test\",\"4\":\"+1 201-555-0142\",\"2.1\":\"12 Rcnry Road\",\"2.3\":\"Rcnry-Cambridge\",\"2.6\":\"United Kingdom\",\"5\":\"Rcnry: a draft message\",\"11\":\"Rcnry draft campaign\",\"12.1\":\"XXXXXXXXXXXX9271\"},\"partial_entry\":{\"id\":null,\"form_id\":1,\"post_id\":null,\"date_created\":\"2026-11-30 09:00:00\",\"ip\":\"192.0.2.10\",\"source_url\":\"https:\\/\\/kcnry-forms.test\\/contact\\/\",\"user_agent\":\"Mozilla\\/5.0 rcnry-draft-ua\",\"created_by\":\"23\",\"currency\":\"GBP\",\"1.3\":\"Rcnry-Ada\",\"1.6\":\"Rcnry-Lovelace\",\"3\":\"rcnry.ada@mail.test\"},\"field_values\":\"\",\"page_number\":1,\"files\":[],\"gform_unique_id\":\"kcnry5f2a\"}'),('e12276eb7c11683a2f812de6b164b95f','rcnry.bea@mail.test',1,'2026-11-30 11:00:00','198.51.100.7','https://kcnry-forms.test/contact/','{\"submitted_values\":{\"3\":\"rcnry.bea@mail.test\"},\"partial_entry\":{\"id\":null,\"form_id\":1,\"post_id\":null,\"date_created\":\"2026-11-30 11:00:00\",\"ip\":\"198.51.100.7\",\"source_url\":\"https:\\/\\/kcnry-forms.test\\/contact\\/\",\"user_agent\":\"Mozilla\\/5.0 rcnry-draft-ua-2\",\"created_by\":null,\"currency\":\"GBP\",\"3\":\"rcnry.bea@mail.test\"},\"field_values\":\"\",\"page_number\":1,\"files\":[],\"gform_unique_id\":\"kcnry5f2b\"}');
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
INSERT INTO `wp_gf_entry` VALUES (1,1,NULL,'2026-12-01 10:00:00','2026-12-01 10:00:00',0,1,'192.0.2.10','https://kcnry-forms.test/contact/?ref=scnry.ref@scnry-mail.it','Mozilla/5.0 rcnry-gf-ua-1','GBP','Paid','2026-12-01 10:00:00',10.00,'stripe','ch_kcnryGf01',1,23,1,'active',12),(2,1,NULL,'2026-12-01 10:00:00','2026-12-01 10:00:00',0,0,'198.51.100.7','https://kcnry-forms.test/contact/','Mozilla/5.0 rcnry-gf-ua-2','GBP',NULL,NULL,NULL,NULL,NULL,NULL,NULL,NULL,'active',12);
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
INSERT INTO `wp_gf_entry_meta` VALUES (1,1,1,'1.3','Rcnry-Ada',''),(2,1,1,'1.6','Rcnry-Lovelace',''),(3,1,1,'2.1','12 Rcnry Road',''),(4,1,1,'2.2','Flat Rcnry 3',''),(5,1,1,'2.3','Rcnry-Cambridge',''),(6,1,1,'2.5','CB1 2AB',''),(7,1,1,'2.6','United Kingdom',''),(8,1,1,'3','rcnry.ada@mail.test',''),(9,1,1,'4','+1 201-555-0142',''),(10,1,1,'5','Rcnry: please call me back\nbefore Friday',''),(11,1,1,'6','https://kcnry-forms.test/wp-content/uploads/gravity_forms/1-kcnryhash/2026/12/Rcnry-Ada-CV.pdf',''),(12,1,1,'7','a:1:{i:0;a:2:{s:5:\"Child\";s:18:\"Rcnry-Kid Lovelace\";s:4:\"Note\";s:25:\"Rcnry is allergic to nuts\";}}',''),(13,1,1,'8','2026-12-01',''),(14,1,1,'9','Kcnry Gold',''),(15,1,1,'10.1','1',''),(16,1,1,'10.2','I agree to the kcnry terms',''),(17,1,1,'10.3','1',''),(18,1,1,'11','Rcnry hidden campaign ref',''),(19,1,1,'12.1','XXXXXXXXXXXX9271',''),(20,1,1,'12.4','Visa',''),(21,1,1,'13','rcnry-sig-5f2a.png',''),(22,1,1,'14','[\"https:\\/\\/kcnry-forms.test\\/wp-content\\/uploads\\/gravity_forms\\/1-kcnryhash\\/2026\\/12\\/rcnry-photo-1.jpg\",\"https:\\/\\/kcnry-forms.test\\/wp-content\\/uploads\\/gravity_forms\\/1-kcnryhash\\/2026\\/12\\/rcnry-photo-2.jpg\"]',''),(23,1,1,'15','2',''),(24,1,1,'userregistration_password','rcnry-reg-pass-0001',''),(25,1,1,'submission_data','a:13:{s:10:\"form_title\";s:13:\"Kcnry contact\";s:14:\"payment_amount\";s:5:\"10.00\";s:5:\"email\";s:19:\"rcnry.ada@mail.test\";s:7:\"address\";s:13:\"12 Rcnry Road\";s:8:\"address2\";s:12:\"Flat Rcnry 3\";s:4:\"city\";s:15:\"Rcnry-Cambridge\";s:5:\"state\";s:0:\"\";s:3:\"zip\";s:7:\"CB1 2AB\";s:7:\"country\";s:2:\"GB\";s:11:\"card_number\";s:16:\"XXXXXXXXXXXX9271\";s:20:\"card_expiration_date\";a:2:{i:0;s:2:\"12\";i:1;s:4:\"2029\";}s:18:\"card_security_code\";s:9:\"rcnry-cvc\";s:9:\"card_name\";s:24:\"Rcnry-Ada Rcnry-Lovelace\";}',''),(26,1,1,'order_data','a:5:{s:2:\"id\";s:14:\"KCNRYPPORDER01\";s:6:\"status\";s:9:\"COMPLETED\";s:5:\"payer\";a:5:{s:4:\"name\";a:2:{s:10:\"given_name\";s:9:\"Rcnry-Ada\";s:7:\"surname\";s:14:\"Rcnry-Lovelace\";}s:13:\"email_address\";s:19:\"rcnry.ada@mail.test\";s:8:\"payer_id\";s:12:\"KCNRYPAYER01\";s:5:\"phone\";a:1:{s:12:\"phone_number\";a:1:{s:15:\"national_number\";s:15:\"+1 201-555-0142\";}}s:7:\"address\";a:6:{s:14:\"address_line_1\";s:13:\"12 Rcnry Road\";s:14:\"address_line_2\";s:12:\"Flat Rcnry 3\";s:12:\"admin_area_2\";s:15:\"Rcnry-Cambridge\";s:12:\"admin_area_1\";s:0:\"\";s:11:\"postal_code\";s:7:\"CB1 2AB\";s:12:\"country_code\";s:2:\"GB\";}}s:14:\"payment_source\";a:1:{s:4:\"card\";a:4:{s:4:\"name\";s:24:\"Rcnry-Ada Rcnry-Lovelace\";s:11:\"last_digits\";s:4:\"9271\";s:6:\"expiry\";s:7:\"2029-12\";s:5:\"brand\";s:4:\"VISA\";}}s:14:\"purchase_units\";a:1:{i:0;a:2:{s:12:\"reference_id\";s:7:\"default\";s:8:\"shipping\";a:2:{s:4:\"name\";a:1:{s:9:\"full_name\";s:24:\"Rcnry-Ada Rcnry-Lovelace\";}s:7:\"address\";a:6:{s:14:\"address_line_1\";s:13:\"12 Rcnry Road\";s:14:\"address_line_2\";s:12:\"Flat Rcnry 3\";s:12:\"admin_area_2\";s:15:\"Rcnry-Cambridge\";s:12:\"admin_area_1\";s:0:\"\";s:11:\"postal_code\";s:7:\"CB1 2AB\";s:12:\"country_code\";s:2:\"GB\";}}}}}',''),(27,1,1,'feed_3_status','a:1:{i:0;a:5:{s:9:\"timestamp\";i:1764580000;s:6:\"status\";s:7:\"success\";s:4:\"code\";s:0:\"\";s:7:\"message\";s:43:\"Rcnry-Ada subscribed as rcnry.ada@mail.test\";s:4:\"data\";a:0:{}}}',''),(28,1,1,'processed_feeds','a:1:{s:21:\"gravityformsmailchimp\";a:1:{i:0;i:3;}}',''),(29,1,1,'payment_gateway','gravityformsstripe',''),(30,1,1,'stripe_customer_id','cus_kcnryGf01',''),(31,1,1,'payment_element_intent_id','pi_kcnryGf01',''),(32,1,1,'9b282a6b96297b2bcbe1c598d9a1a3df94569cb5906a5daeaf83e737e045715b46d5dd267e3bde729ee5c9a84024f5e4316817848fc00a8189ead1bc8103f06b','a:3:{s:4:\"path\";s:83:\"/var/www/html/wp-content/uploads/gravity_forms/1-kcnryhash/2026/12/Rcnry-Ada-CV.pdf\";s:3:\"url\";s:94:\"https://kcnry-forms.test/wp-content/uploads/gravity_forms/1-kcnryhash/2026/12/Rcnry-Ada-CV.pdf\";s:9:\"file_name\";s:16:\"Rcnry-Ada-CV.pdf\";}',''),(33,1,2,'1.3','Rcnry-Bea',''),(34,1,2,'1.6','Rcnry-Guest',''),(35,1,2,'2.1','350 Rcnry Avenue',''),(36,1,2,'2.3','Rcnry-New York',''),(37,1,2,'2.4','New York',''),(38,1,2,'2.5','10001',''),(39,1,2,'2.6','United States',''),(40,1,2,'3','rcnry.bea@mail.test',''),(41,1,2,'4','(212) 555-0187',''),(42,1,2,'5','Rcnry: is the Gold plan open to guests','');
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
INSERT INTO `wp_gf_entry_notes` VALUES (1,1,'Rcnry Admin Display',1,'2026-12-01 10:00:00','Rcnry called, she moved to 12 Rcnry Road','user',NULL),(2,1,'Admin Notification (ID: 5a1b2c3d4e5f6)',0,'2026-12-01 10:00:00','WordPress successfully passed the notification email to the sending server. Sent to scnry.note@scnry-mail.it','notification','success'),(3,1,'Stripe',0,'2026-12-01 10:00:00','Payment is complete. Amount: £10.00. Transaction Id: ch_kcnryGf01.','success','');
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
INSERT INTO `wp_gf_form_meta` VALUES (1,'{\"title\":\"Kcnry contact\",\"description\":\"\",\"labelPlacement\":\"top_label\",\"id\":1,\"fields\":[{\"type\":\"name\",\"id\":1,\"label\":\"Name\",\"nameFormat\":\"advanced\",\"inputs\":[{\"id\":\"1.3\",\"label\":\"First\"},{\"id\":\"1.6\",\"label\":\"Last\"}]},{\"type\":\"address\",\"id\":2,\"label\":\"Address\",\"inputs\":[{\"id\":\"2.1\",\"label\":\"Street Address\"},{\"id\":\"2.2\",\"label\":\"Address Line 2\"},{\"id\":\"2.3\",\"label\":\"City\"},{\"id\":\"2.4\",\"label\":\"State\"},{\"id\":\"2.5\",\"label\":\"ZIP\"},{\"id\":\"2.6\",\"label\":\"Country\"}]},{\"type\":\"email\",\"id\":3,\"label\":\"Email\"},{\"type\":\"phone\",\"id\":4,\"label\":\"Phone\",\"phoneFormat\":\"international\"},{\"type\":\"textarea\",\"id\":5,\"label\":\"Message\"},{\"type\":\"fileupload\",\"id\":6,\"label\":\"CV\",\"multipleFiles\":false},{\"type\":\"list\",\"id\":7,\"label\":\"Children\",\"enableColumns\":true,\"choices\":[{\"text\":\"Child\",\"value\":\"Child\"},{\"text\":\"Note\",\"value\":\"Note\"}]},{\"type\":\"date\",\"id\":8,\"label\":\"Date\"},{\"type\":\"select\",\"id\":9,\"label\":\"Plan\",\"choices\":[{\"text\":\"Kcnry Gold\",\"value\":\"Kcnry Gold\"},{\"text\":\"Kcnry Silver\",\"value\":\"Kcnry Silver\"}]},{\"type\":\"consent\",\"id\":10,\"label\":\"Consent\",\"inputs\":[{\"id\":\"10.1\"},{\"id\":\"10.2\"},{\"id\":\"10.3\"}]},{\"type\":\"hidden\",\"id\":11,\"label\":\"Campaign\"},{\"type\":\"creditcard\",\"id\":12,\"label\":\"Card\",\"inputs\":[{\"id\":\"12.1\"},{\"id\":\"12.4\"}]},{\"type\":\"signature\",\"id\":13,\"label\":\"Signature\"},{\"type\":\"fileupload\",\"id\":14,\"label\":\"Photos\",\"multipleFiles\":true},{\"type\":\"number\",\"id\":15,\"label\":\"Seats\"}],\"version\":\"3.2.3.1\",\"personalData\":{\"preventIP\":false}}',NULL,'{\"5a1b2c3d4e5f7\":{\"id\":\"5a1b2c3d4e5f7\",\"name\":\"Default Confirmation\",\"isDefault\":true,\"type\":\"message\",\"message\":\"Thanks {Name (First):1.3}! Questions? Write to rcnry.gfhelp@mail.test.\",\"url\":\"\",\"pageId\":\"\",\"queryString\":\"email={Email:3}\"}}','{\"5a1b2c3d4e5f6\":{\"id\":\"5a1b2c3d4e5f6\",\"isActive\":true,\"name\":\"Admin Notification\",\"event\":\"form_submission\",\"to\":\"rcnry.gfto@mail.test, {admin_email}\",\"toType\":\"email\",\"toEmail\":\"rcnry.gfto@mail.test, {admin_email}\",\"from\":\"rcnry.gffrom@mail.test\",\"fromName\":\"Rcnry Forms Desk\",\"replyTo\":\"rcnry.gfreply@mail.test\",\"cc\":\"rcnry.gfcc@mail.test\",\"bcc\":\"rcnry.gfbcc@mail.test\",\"subject\":\"New submission from {Name (First):1.3}\",\"message\":\"{all_fields}\",\"routing\":[{\"fieldId\":\"9\",\"operator\":\"is\",\"value\":\"Kcnry Gold\",\"email\":\"rcnry.gfroute@mail.test\"}]},\"5a1b2c3d4e5f8\":{\"id\":\"5a1b2c3d4e5f8\",\"isActive\":true,\"name\":\"User Notification\",\"event\":\"form_submission\",\"to\":\"3\",\"toType\":\"field\",\"toField\":\"3\",\"from\":\"{admin_email}\",\"fromName\":\"\",\"replyTo\":\"{Email:3}\",\"cc\":\"\",\"bcc\":\"\",\"subject\":\"Thanks, {Name (First):1.3}\",\"message\":\"{all_fields}\"}}');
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
INSERT INTO `wp_gf_form_revisions` VALUES (1,1,'{\"title\":\"Kcnry contact\",\"id\":1,\"fields\":[{\"type\":\"consent\",\"id\":10,\"label\":\"Consent\",\"description\":\"Questions: scnry.legal@scnry-mail.it\"}]}','2026-12-01 10:00:00');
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
INSERT INTO `wp_gf_rest_api_keys` VALUES (1,1,'Kcnry ERP key','read','rcnry00000000000000000000000000000000000000000000000000000000001','cs_rcnry00000000000000000000000000000000001','a:1:{i:1764580000;a:1:{i:0;s:15:\"rcnry-nonce-001\";}}','kcnry01','2026-12-01 10:00:00');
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
INSERT INTO `wp_nf3_action_meta` VALUES (1,1,'to','rcnry.nfto@mail.test,{wp:admin_email}','to','rcnry.nfto@mail.test,{wp:admin_email}'),(2,1,'reply_to','rcnry.nfreply@mail.test','reply_to','rcnry.nfreply@mail.test'),(3,1,'from_name','Rcnry Nf Sender','from_name','Rcnry Nf Sender'),(4,1,'from_address','rcnry.nffrom@mail.test','from_address','rcnry.nffrom@mail.test'),(5,1,'cc','rcnry.nfcc@mail.test','cc','rcnry.nfcc@mail.test'),(6,1,'bcc','rcnry.nfbcc@mail.test,{field:email_1}','bcc','rcnry.nfbcc@mail.test,{field:email_1}'),(7,1,'email_subject','Kcnry submission from {field:firstname_1}','email_subject','Kcnry submission from {field:firstname_1}'),(8,1,'email_message','{fields_table}','email_message','{fields_table}');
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
INSERT INTO `wp_nf3_chunks` VALUES (1,'nf_form_1_publishing_0','{\"actions\":[{\"type\":\"email\",\"to\":\"rcnry.nfchunk@mail.test,{wp:admin_email}\",\"reply_to\":\"rcnry.nfreply@mail.test\",\"from_name\":\"Rcnry Nf Sender\",\"from_address\":\"rcnry.nffrom@mail.test\",\"cc\":\"rcnry.nfcc@mail.test\",\"bcc\":\"rcnry.nfbcc@mail.test,{field:email_1}\"}]}');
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
INSERT INTO `wp_nf3_upgrades` VALUES (1,'a:2:{s:8:\"settings\";a:1:{s:5:\"title\";s:13:\"Kcnry NF form\";}s:7:\"actions\";a:1:{i:0;s:294:\"a:7:{s:4:\"type\";s:5:\"email\";s:2:\"to\";s:21:\"rcnry.nfold@mail.test\";s:8:\"reply_to\";s:23:\"rcnry.nfreply@mail.test\";s:9:\"from_name\";s:15:\"Rcnry Nf Sender\";s:12:\"from_address\";s:22:\"rcnry.nffrom@mail.test\";s:2:\"cc\";s:20:\"rcnry.nfcc@mail.test\";s:3:\"bcc\";s:37:\"rcnry.nfbcc@mail.test,{field:email_1}\";}\";}}',2,0);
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
INSERT INTO `wp_options` VALUES (1,'siteurl','https://kcnry-forms.test','on'),(2,'rg_gforms_key','rcnry-gf-license-key-0001','on'),(3,'gf_site_key','kcnry-gf-site-key','on'),(4,'gf_site_secret','rcnry-gf-site-secret','on'),(5,'gform_installation_wizard_license_key','rcnry-gf-wizard-key','on'),(6,'rg_gforms_captcha_public_key','kcnry-gf-captcha-public','on'),(7,'rg_gforms_captcha_private_key','rcnry-gf-captcha-private','on'),(8,'gravityformsaddon_gravityformsrecaptcha_settings','a:4:{s:11:\"site_key_v2\";s:17:\"kcnry-site-key-v2\";s:13:\"secret_key_v2\";s:25:\"rcnry-recaptcha-secret-v2\";s:11:\"site_key_v3\";s:17:\"kcnry-site-key-v3\";s:13:\"secret_key_v3\";s:25:\"rcnry-recaptcha-secret-v3\";}','on'),(9,'gravityformsaddon_gravityformswebapi_settings','a:3:{s:7:\"enabled\";s:1:\"1\";s:10:\"public_key\";s:19:\"kcnry-webapi-public\";s:11:\"private_key\";s:20:\"rcnry-webapi-private\";}','on'),(10,'gravityformsaddon_gravityformsstripe_settings','a:9:{s:8:\"api_mode\";s:4:\"live\";s:20:\"live_publishable_key\";s:25:\"kcnry-gf-live-publishable\";s:15:\"live_secret_key\";s:16:\"sk_live_rcnry-gf\";s:20:\"test_publishable_key\";s:25:\"kcnry-gf-test-publishable\";s:15:\"test_secret_key\";s:16:\"sk_test_rcnry-gf\";s:19:\"live_signing_secret\";s:19:\"whsec_rcnry-gf-live\";s:19:\"test_signing_secret\";s:19:\"whsec_rcnry-gf-test\";s:15:\"live_auth_token\";a:2:{s:14:\"stripe_user_id\";s:14:\"acct_kcnryGf01\";s:13:\"refresh_token\";s:16:\"rt_rcnry-gf-live\";}s:15:\"test_auth_token\";a:2:{s:14:\"stripe_user_id\";s:14:\"acct_kcnryGf02\";s:13:\"refresh_token\";s:16:\"rt_rcnry-gf-test\";}}','on'),(11,'gravityformsaddon_gravityformsmailchimp_settings','a:3:{s:12:\"access_token\";s:22:\"rcnry-mailchimp-access\";s:6:\"apiKey\";s:23:\"rcnry-mailchimp-key-us1\";s:13:\"server_prefix\";s:3:\"us1\";}','on'),(12,'gf_mailchimp_settings','a:1:{s:6:\"apiKey\";s:23:\"rcnry-mailchimp-old-key\";}','on'),(13,'gravityformsaddon_gravityformsppcp_settings','{\"encrypted\":true,\"value\":\"rcnryEncryptedPpcpSettings0001==\"}','on'),(14,'wpforms_license','a:3:{s:3:\"key\";s:21:\"rcnry-wpforms-license\";s:4:\"type\";s:3:\"pro\";s:10:\"is_expired\";b:0;}','on'),(15,'wpforms_license_key_hash','rcnry-wpforms-license-hash','on'),(16,'wpforms_product_events_license','rcnry-wpforms-events-license','on'),(17,'wpforms_crypto_secret_key','rcnry-wpforms-crypto-key','on'),(18,'wpforms_connect','rcnry-wpforms-connect','on'),(19,'wpforms_connect_token','rcnry-wpforms-connect-token','on'),(20,'wpforms_settings','a:16:{s:14:\"recaptcha-type\";s:2:\"v2\";s:18:\"recaptcha-site-key\";s:23:\"kcnry-wp-recaptcha-site\";s:20:\"recaptcha-secret-key\";s:25:\"rcnry-wp-recaptcha-secret\";s:19:\"hcaptcha-secret-key\";s:24:\"rcnry-wp-hcaptcha-secret\";s:20:\"turnstile-secret-key\";s:25:\"rcnry-wp-turnstile-secret\";s:27:\"stripe-live-publishable-key\";s:25:\"kcnry-wp-live-publishable\";s:22:\"stripe-live-secret-key\";s:16:\"sk_live_rcnry-wp\";s:22:\"stripe-test-secret-key\";s:16:\"sk_test_rcnry-wp\";s:27:\"stripe-webhooks-secret-live\";s:19:\"whsec_rcnry-wp-live\";s:27:\"stripe-webhooks-secret-test\";s:19:\"whsec_rcnry-wp-test\";s:27:\"square-webhooks-secret-live\";s:20:\"rcnry-wp-square-hook\";s:30:\"square-webhooks-secret-sandbox\";s:28:\"rcnry-wp-square-hook-sandbox\";s:33:\"geolocation-google-places-api-key\";s:19:\"rcnry-wp-places-key\";s:38:\"geolocation-mapbox-search-access-token\";s:21:\"rcnry-wp-mapbox-token\";s:26:\"email-summaries-recipients\";s:45:\"rcnry.wpsum@mail.test, rcnry.wpsum2@mail.test\";s:26:\"email-summaries-from-email\";s:22:\"rcnry.wpfrom@mail.test\";}','on'),(21,'wpforms_stripe_connections','a:1:{s:4:\"live\";a:3:{s:12:\"access_token\";s:22:\"rcnry-wp-stripe-access\";s:13:\"refresh_token\";s:23:\"rcnry-wp-stripe-refresh\";s:10:\"account_id\";s:14:\"acct_kcnryWp01\";}}','on'),(22,'wpforms_square_connections','a:1:{s:10:\"production\";a:4:{s:12:\"access_token\";s:22:\"rcnry-wp-square-access\";s:13:\"refresh_token\";s:23:\"rcnry-wp-square-refresh\";s:9:\"client_id\";s:19:\"kcnry-square-client\";s:11:\"merchant_id\";s:15:\"KCNRYSQMERCHANT\";}}','on'),(23,'wpforms_paypal_commerce_connections','a:1:{s:4:\"live\";a:7:{s:12:\"access_token\";s:18:\"rcnry-wp-pp-access\";s:12:\"client_token\";s:24:\"rcnry-wp-pp-client-token\";s:16:\"sdk_client_token\";s:21:\"rcnry-wp-pp-sdk-token\";s:6:\"secret\";s:18:\"rcnry-wp-pp-secret\";s:13:\"refresh_token\";s:19:\"rcnry-wp-pp-refresh\";s:9:\"client_id\";s:15:\"kcnry-pp-client\";s:11:\"merchant_id\";s:15:\"KCNRYPPMERCHANT\";}}','on'),(24,'wpforms_providers','a:3:{s:4:\"drip\";a:1:{s:11:\"kcnrydrip01\";a:3:{s:9:\"api_token\";s:16:\"rcnry-drip-token\";s:5:\"label\";s:10:\"Kcnry Drip\";s:4:\"date\";i:1764580000;}}s:11:\"mailchimpv3\";a:1:{s:9:\"kcnrymc01\";a:3:{s:7:\"api_key\";s:16:\"rcnry-mc-key-us1\";s:5:\"label\";s:8:\"Kcnry MC\";s:4:\"date\";i:1764580000;}}s:19:\"constant-contact-v3\";a:1:{s:9:\"kcnrycc01\";a:5:{s:12:\"access_token\";s:15:\"rcnry-cc-access\";s:13:\"refresh_token\";s:16:\"rcnry-cc-refresh\";s:5:\"email\";s:28:\"scnry.provider@scnry-mail.it\";s:5:\"label\";s:8:\"Kcnry CC\";s:4:\"date\";i:1764580000;}}}','on'),(25,'wpforms_lite_connect','a:2:{s:4:\"site\";a:2:{s:3:\"key\";s:17:\"rcnry-lc-site-key\";s:5:\"nonce\";s:14:\"rcnry-lc-nonce\";}s:12:\"access_token\";s:15:\"rcnry-lc-access\";}','on'),(26,'wpforms_lite_connect_staging','a:2:{s:4:\"site\";a:2:{s:3:\"key\";s:18:\"rcnry-lcs-site-key\";s:5:\"nonce\";s:15:\"rcnry-lcs-nonce\";}s:12:\"access_token\";s:16:\"rcnry-lcs-access\";}','on'),(27,'wpcf7','a:7:{s:7:\"version\";s:5:\"6.2.6\";s:9:\"recaptcha\";a:1:{s:20:\"kcnry-recaptcha-site\";s:26:\"rcnry-cf7-recaptcha-secret\";}s:9:\"turnstile\";a:1:{s:20:\"kcnry-turnstile-site\";s:26:\"rcnry-cf7-turnstile-secret\";}s:10:\"sendinblue\";a:1:{s:7:\"api_key\";s:19:\"rcnry-cf7-brevo-key\";}s:6:\"stripe\";a:1:{s:8:\"api_keys\";a:2:{s:11:\"publishable\";s:21:\"kcnry-cf7-publishable\";s:6:\"secret\";s:17:\"sk_live_rcnry-cf7\";}}s:16:\"constant_contact\";a:4:{s:9:\"client_id\";s:19:\"rcnry-cf7-cc-client\";s:13:\"client_secret\";s:19:\"rcnry-cf7-cc-secret\";s:12:\"access_token\";s:19:\"rcnry-cf7-cc-access\";s:13:\"refresh_token\";s:20:\"rcnry-cf7-cc-refresh\";}s:13:\"bulk_validate\";a:4:{s:9:\"timestamp\";i:1764580000;s:7:\"version\";s:5:\"6.2.6\";s:11:\"count_valid\";i:1;s:13:\"count_invalid\";i:0;}}','on'),(28,'_fluentform_reCaptcha_details','a:3:{s:7:\"siteKey\";s:23:\"kcnry-ff-recaptcha-site\";s:9:\"secretKey\";s:25:\"rcnry-ff-recaptcha-secret\";s:11:\"api_version\";s:2:\"v2\";}','on'),(29,'_fluentform_hCaptcha_details','a:2:{s:7:\"siteKey\";s:22:\"kcnry-ff-hcaptcha-site\";s:9:\"secretKey\";s:24:\"rcnry-ff-hcaptcha-secret\";}','on'),(30,'_fluentform_turnstile_details','a:2:{s:7:\"siteKey\";s:23:\"kcnry-ff-turnstile-site\";s:9:\"secretKey\";s:25:\"rcnry-ff-turnstile-secret\";}','on'),(31,'_fluentform_mailchimp_details','a:2:{s:6:\"apiKey\";s:22:\"rcnry-ff-mailchimp-key\";s:6:\"status\";b:1;}','on'),(32,'_fluentform_openai_settings','a:2:{s:12:\"access_token\";s:19:\"rcnry-ff-openai-key\";s:6:\"status\";b:1;}','on'),(33,'_fluentform_cleantalk_details','a:2:{s:9:\"accessKey\";s:22:\"rcnry-ff-cleantalk-key\";s:6:\"status\";b:1;}','on'),(34,'_fluentform_email_report_summary','a:1:{s:17:\"custom_recipients\";s:42:\"rcnry.ffreport@mail.test, {wp.admin_email}\";}','on'),(35,'_fluentform_telegram_settings','a:3:{s:9:\"bot_token\";s:23:\"rcnry-ff-telegram-token\";s:7:\"chat_id\";s:10:\"kcnry-chat\";s:6:\"status\";b:1;}','on'),(36,'fluentform_payment_settings_mollie','a:4:{s:9:\"is_active\";s:3:\"yes\";s:12:\"payment_mode\";s:4:\"live\";s:12:\"live_api_key\";s:20:\"live_rcnry-ff-mollie\";s:12:\"test_api_key\";s:20:\"test_rcnry-ff-mollie\";}','on'),(37,'_fluentform_encryption_key','rcnry-ff-encryption-key','on'),(38,'_fluentform_security_salt','rcnry-ff-security-salt','on'),(39,'fluentform_stripe_webhook_secret','whsec_rcnry-ff','on'),(40,'_fluentform_global_form_settings','a:2:{s:6:\"layout\";a:1:{s:14:\"labelPlacement\";s:3:\"top\";}s:4:\"misc\";a:2:{s:12:\"geo_provider\";s:9:\"ipinfo.io\";s:18:\"geo_provider_token\";s:18:\"rcnry-ff-geo-token\";}}','on'),(41,'fluentform_payment_settings_stripe','a:7:{s:9:\"is_active\";s:3:\"yes\";s:12:\"payment_mode\";s:4:\"live\";s:20:\"live_publishable_key\";s:25:\"kcnry-ff-live-publishable\";s:15:\"live_secret_key\";s:23:\"v2:rcnry-ff-stripe-live\";s:20:\"test_publishable_key\";s:25:\"kcnry-ff-test-publishable\";s:15:\"test_secret_key\";s:23:\"v2:rcnry-ff-stripe-test\";s:15:\"live_account_id\";s:14:\"acct_kcnryFf01\";}','on'),(42,'fluentform_payment_settings_paypal','a:3:{s:9:\"is_active\";s:3:\"yes\";s:12:\"paypal_email\";s:21:\"rcnry.adapp@mail.test\";s:13:\"client_secret\";s:22:\"rcnry-ff-paypal-secret\";}','on'),(43,'_fluentform_activecampaign_settings','a:3:{s:6:\"apiUrl\";s:26:\"https://kcnry.api-us1.test\";s:6:\"apiKey\";s:15:\"rcnry-ff-ac-key\";s:6:\"status\";b:1;}','on'),(44,'_ff_fluentform_pro_license_key','rcnry-ff-pro-license','on'),(45,'_ff_fluentform_pro_license_status_checking','a:4:{s:6:\"status\";s:5:\"valid\";s:13:\"customer_name\";s:19:\"Rcnry Licensee Name\";s:14:\"customer_email\";s:25:\"rcnry.fflicense@mail.test\";s:7:\"expires\";s:19:\"2027-12-01 00:00:00\";}','on'),(46,'ninja_forms_settings','a:7:{s:18:\"recaptcha_site_key\";s:23:\"kcnry-nf-recaptcha-site\";s:20:\"recaptcha_secret_key\";s:25:\"rcnry-nf-recaptcha-secret\";s:22:\"recaptcha_secret_key_3\";s:27:\"rcnry-nf-recaptcha-secret-3\";s:19:\"hcaptcha_secret_key\";s:24:\"rcnry-nf-hcaptcha-secret\";s:20:\"turnstile_secret_key\";s:25:\"rcnry-nf-turnstile-secret\";s:30:\"ninja-forms-mail-chimp_license\";s:26:\"rcnry-nf-mailchimp-license\";s:19:\"delete_on_uninstall\";i:0;}','on'),(47,'nf_paypal_connect','a:2:{s:10:\"credential\";s:26:\"rcnry-nf-paypal-credential\";s:11:\"merchant_id\";s:15:\"KCNRYNFMERCHANT\";}','on'),(48,'_wp_session_kcnry01','a:3:{s:18:\"nf_processing_data\";a:1:{s:6:\"fields\";a:2:{s:1:\"9\";a:1:{s:5:\"value\";s:19:\"rcnry.ada@mail.test\";}s:1:\"7\";a:1:{s:5:\"value\";s:9:\"Rcnry-Ada\";}}}s:23:\"nf_processing_form_data\";a:1:{s:7:\"form_id\";i:1;}s:24:\"nf_processing_form_cache\";a:1:{s:2:\"id\";i:1;}}','off'),(49,'_wp_session_expires_kcnry01','1764600000','off');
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
INSERT INTO `wp_postmeta` VALUES (1001,300,'_form','<label> Your name\n    [text* your-name autocomplete:name] </label>\n\n<label> First name\n    [text your-first autocomplete:given-name] </label>\n\n<label> Last name\n    [text your-last autocomplete:family-name] </label>\n\n<label> Your email\n    [email* your-email autocomplete:email] </label>\n\n<label> Phone\n    [tel your.phone] </label>\n\n<label> Subject\n    [text* your-subject] </label>\n\n<label> Your message (optional)\n    [textarea your-message] </label>\n\n<label> CV\n    [file your-file] </label>\n\n<label> Topic\n    [select your-topic \"Kcnry billing\" \"Kcnry other\"] </label>\n\n[acceptance your-consent] Kcnry terms [/acceptance]\n\n<label> Date\n    [date your-date] </label>\n\n[hidden your-ref]\n\n[submit \"Submit\"]'),(1002,300,'_mail','a:9:{s:6:\"active\";b:1;s:7:\"subject\";s:30:\"[_site_title] \"[your-subject]\"\";s:6:\"sender\";s:41:\"[_site_title] <rcnry.cf7sender@mail.test>\";s:9:\"recipient\";s:42:\"rcnry.cf7to@mail.test, [_site_admin_email]\";s:4:\"body\";s:70:\"From: [your-name] [your-email]\nSubject: [your-subject]\n\n[your-message]\";s:18:\"additional_headers\";s:76:\"Reply-To: [your-email]\nCc: rcnry.cf7cc@mail.test\nBcc: rcnry.cf7bcc@mail.test\";s:11:\"attachments\";s:0:\"\";s:8:\"use_html\";b:0;s:13:\"exclude_blank\";b:0;}'),(1003,300,'_mail_2','a:9:{s:6:\"active\";b:0;s:7:\"subject\";s:30:\"[_site_title] \"[your-subject]\"\";s:6:\"sender\";s:42:\"[_site_title] <rcnry.cf7sender2@mail.test>\";s:9:\"recipient\";s:36:\"[your-email], rcnry.cf7to2@mail.test\";s:4:\"body\";s:39:\"Thanks for your message:\n[your-message]\";s:18:\"additional_headers\";s:34:\"Reply-To: rcnry.cf7reply@mail.test\";s:11:\"attachments\";s:0:\"\";s:8:\"use_html\";b:0;s:13:\"exclude_blank\";b:0;}'),(1004,300,'_messages','a:2:{s:12:\"mail_sent_ok\";s:45:\"Thank you for your message. It has been sent.\";s:12:\"mail_sent_ng\";s:47:\"There was an error trying to send your message.\";}'),(1005,300,'_additional_settings','flamingo_email: \"[your-email]\"\nflamingo_name: \"[your-name]\"\nflamingo_subject: \"[your-subject]\"'),(1006,300,'_locale','en_GB'),(1007,300,'_hash','kcnry0cf70hash0300'),(1008,310,'_subject','Rcnry question about my order'),(1009,310,'_from','Rcnry-Ada Rcnry-Lovelace <rcnry.ada@mail.test>'),(1010,310,'_from_name','Rcnry-Ada Rcnry-Lovelace'),(1011,310,'_from_email','rcnry.ada@mail.test'),(1012,310,'_field_your-name','Rcnry-Ada Rcnry-Lovelace'),(1013,310,'_field_your-first','Rcnry-Ada'),(1014,310,'_field_your-last','Rcnry-Lovelace'),(1015,310,'_field_your-email','rcnry.ada@mail.test'),(1016,310,'_field_yourphone','+1 201-555-0142'),(1017,310,'_field_your-subject','Rcnry question about my order'),(1018,310,'_field_your-message','Rcnry: my parcel went to the wrong door'),(1019,310,'_field_your-file','Rcnry-Ada-Letter.pdf'),(1020,310,'_field_your-topic','Kcnry billing'),(1021,310,'_field_your-consent','1'),(1022,310,'_field_your-date','2026-12-01'),(1023,310,'_field_your-ref','Rcnry hidden contact ref'),(1024,310,'_fields','a:12:{s:9:\"your-name\";N;s:10:\"your-first\";N;s:9:\"your-last\";N;s:10:\"your-email\";N;s:10:\"your.phone\";N;s:12:\"your-subject\";N;s:12:\"your-message\";N;s:9:\"your-file\";N;s:10:\"your-topic\";N;s:12:\"your-consent\";N;s:9:\"your-date\";N;s:8:\"your-ref\";N;}'),(1025,310,'_meta','a:17:{s:9:\"remote_ip\";s:10:\"192.0.2.10\";s:11:\"remote_port\";s:5:\"54321\";s:10:\"user_agent\";s:24:\"Mozilla/5.0 rcnry-cf7-ua\";s:3:\"url\";s:33:\"https://kcnry-forms.test/contact/\";s:8:\"unit_tag\";s:17:\"wpcf7-f300-p12-o1\";s:7:\"post_id\";s:2:\"12\";s:9:\"post_name\";s:7:\"contact\";s:10:\"post_title\";s:7:\"Contact\";s:8:\"post_url\";s:33:\"https://kcnry-forms.test/contact/\";s:11:\"post_author\";s:19:\"Rcnry Admin Display\";s:17:\"post_author_email\";s:21:\"rcnry.admin@mail.test\";s:10:\"site_title\";s:11:\"Kcnry Forms\";s:8:\"site_url\";s:24:\"https://kcnry-forms.test\";s:16:\"site_admin_email\";s:25:\"rcnry.siteadmin@mail.test\";s:10:\"user_login\";s:9:\"rcnry_ada\";s:10:\"user_email\";s:19:\"rcnry.ada@mail.test\";s:17:\"user_display_name\";s:17:\"Rcnry Ada Display\";}'),(1026,310,'_akismet','a:5:{s:14:\"comment_author\";s:24:\"Rcnry-Ada Rcnry-Lovelace\";s:20:\"comment_author_email\";s:19:\"rcnry.ada@mail.test\";s:15:\"comment_content\";s:39:\"Rcnry: my parcel went to the wrong door\";s:7:\"user_ip\";s:10:\"192.0.2.10\";s:10:\"user_agent\";s:24:\"Mozilla/5.0 rcnry-cf7-ua\";}'),(1027,310,'_submission_status','mail_sent'),(1028,310,'_hash','kcnry0inbound0hash0310'),(1029,320,'_email','rcnry.ada@mail.test'),(1030,320,'_name','Rcnry-Ada Rcnry-Lovelace'),(1031,320,'_props','a:3:{s:10:\"first_name\";s:9:\"Rcnry-Ada\";s:9:\"last_name\";s:14:\"Rcnry-Lovelace\";s:4:\"name\";s:24:\"Rcnry-Ada Rcnry-Lovelace\";}'),(1032,320,'_last_contacted','2026-12-01 10:00:00'),(1033,400,'_form_id','1'),(1034,400,'_seq_num','1'),(1035,400,'_field_7','Rcnry-Ada'),(1036,400,'_field_8','Rcnry-Lovelace'),(1037,400,'_field_9','rcnry.ada@mail.test'),(1038,400,'_field_10','+1 201-555-0142'),(1039,400,'_field_11','12 Rcnry Road'),(1040,400,'_field_12','Rcnry-Cambridge'),(1041,400,'_field_13','CB1 2AB'),(1042,400,'_field_14','Rcnry: ring twice please'),(1043,400,'_field_15','a:2:{s:6:\"15.1_0\";a:2:{s:2:\"id\";s:6:\"15.1_0\";s:5:\"value\";s:10:\"Rcnry-Zoë\";}s:6:\"15.2_0\";a:2:{s:2:\"id\";s:6:\"15.2_0\";s:5:\"value\";s:19:\"Rcnry repeater note\";}}'),(1044,400,'_field_16','{\"signature_type\":\"typed\",\"typed_name\":\"Rcnry-Ada Rcnry-Lovelace\",\"font\":\"kcnry\"}'),(1045,400,'_field_17','https://kcnry-forms.test/wp-content/uploads/ninja-forms/1/rcnry-nf-upload.pdf'),(1046,400,'_field_18','kcnry-gold'),(1047,400,'_field_19','12/01/2026'),(1048,400,'_field_20','Rcnry hidden ref'),(1049,400,'_field_21','Flat Rcnry 3'),(1050,400,'_field_22','rcnry-nf-card-block'),(1051,400,'_field_23','rcnry-4111-card-number'),(1052,400,'_field_24','rcnry-cvc'),(1053,400,'_field_25','rcnry-12/2029'),(1054,400,'_field_26','Rcnry-Ada Rcnry-Lovelace'),(1055,400,'_field_27','rcnry-cb1-zip'),(1056,400,'_field_28','rcnry-nf-pass-0001'),(1057,400,'_field_29','rcnry-nf-pass-0001'),(1058,400,'_field_30','rcnry-nf-recaptcha-response'),(1059,400,'_field_31','rcnry-nf-recaptcha-v3-response'),(1060,400,'_field_32','rcnry-nf-hcaptcha-response'),(1061,400,'_field_33','rcnry-nf-turnstile-response'),(1062,400,'paypal_order_id','KCNRYNFPP01'),(1063,400,'paypal_transaction_id','KCNRYNFTX01'),(1064,400,'paypal_status','COMPLETED'),(1065,12,'_field_kcnry_color','kcnry blue');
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
INSERT INTO `wp_posts` VALUES (12,1,'2026-12-01 10:00:00','2026-12-01 10:00:00','[contact-form-7 id=\"300\"]','Contact','','publish','closed','closed','','contact','','','2026-12-01 10:00:00','2026-12-01 10:00:00','',0,'https://kcnry-forms.test/?post_type=page&p=12',0,'page','',0),(100,1,'2026-12-01 10:00:00','2026-12-01 10:00:00','{\"fields\":{\"1\":{\"id\":\"1\",\"type\":\"name\",\"label\":\"Name\",\"format\":\"first-last\"},\"2\":{\"id\":\"2\",\"type\":\"email\",\"label\":\"Email\"},\"3\":{\"id\":\"3\",\"type\":\"phone\",\"label\":\"Phone\"}},\"id\":\"100\",\"field_id\":17,\"settings\":{\"form_title\":\"Kcnry contact\",\"notifications\":{\"1\":{\"notification_name\":\"Default Notification\",\"email\":\"rcnry.wpto@mail.test, {admin_email}\",\"subject\":\"New Entry: Kcnry contact\",\"sender_name\":\"Rcnry Wp Sender\",\"sender_address\":\"rcnry.wpsender@mail.test\",\"replyto\":\"{field_id=\\\"2\\\"}\",\"carboncopy\":\"rcnry.wpcc@mail.test\",\"message\":\"{all_fields}\"},\"2\":{\"notification_name\":\"Copy to the submitter\",\"email\":\"{field_id=\\\"2\\\"}\",\"subject\":\"Your entry\",\"sender_name\":\"\",\"sender_address\":\"{admin_email}\",\"replyto\":\"rcnry.wpreply@mail.test\",\"carboncopy\":\"\",\"message\":\"{all_fields}\"}},\"confirmations\":{\"1\":{\"type\":\"message\",\"message\":\"<p>Thanks, we will reply soon.<\\/p>\"}}},\"meta\":{\"template\":\"blank\"}}','Kcnry contact','','publish','closed','closed','','kcnry-contact','','','2026-12-01 10:00:00','2026-12-01 10:00:00','',0,'https://kcnry-forms.test/?post_type=wpforms&p=100',0,'wpforms','',0),(110,1,'2026-12-01 10:00:00','2026-12-01 10:00:00','{\"fields\":{\"1\":{\"id\":\"1\",\"type\":\"email\",\"label\":\"Email\"}},\"id\":\"110\",\"field_id\":2,\"settings\":{\"form_title\":\"Kcnry template\",\"notifications\":{\"1\":{\"notification_name\":\"Default Notification\",\"email\":\"rcnry.wptplto@mail.test, {admin_email}\",\"subject\":\"New Entry: Kcnry template\",\"sender_name\":\"Rcnry Template Sender\",\"sender_address\":\"rcnry.wptplsender@mail.test\",\"replyto\":\"rcnry.wptplreply@mail.test\",\"carboncopy\":\"rcnry.wptplcc@mail.test\",\"message\":\"{all_fields}\"}}},\"meta\":{\"template\":\"kcnry-template\"}}','Kcnry template','','publish','closed','closed','','kcnry-template','','','2026-12-01 10:00:00','2026-12-01 10:00:00','',0,'https://kcnry-forms.test/?post_type=wpforms-template&p=110',0,'wpforms-template','',0),(300,1,'2026-12-01 10:00:00','2026-12-01 10:00:00','<label> Your name\n    [text* your-name autocomplete:name] </label>\n\n<label> First name\n    [text your-first autocomplete:given-name] </label>\n\n<label> Last name\n    [text your-last autocomplete:family-name] </label>\n\n<label> Your email\n    [email* your-email autocomplete:email] </label>\n\n<label> Phone\n    [tel your.phone] </label>\n\n<label> Subject\n    [text* your-subject] </label>\n\n<label> Your message (optional)\n    [textarea your-message] </label>\n\n<label> CV\n    [file your-file] </label>\n\n<label> Topic\n    [select your-topic \"Kcnry billing\" \"Kcnry other\"] </label>\n\n[acceptance your-consent] Kcnry terms [/acceptance]\n\n<label> Date\n    [date your-date] </label>\n\n[hidden your-ref]\n\n[submit \"Submit\"]\n1\n[_site_title] \"[your-subject]\"\n[_site_title] <rcnry.cf7sender@mail.test>\nrcnry.cf7to@mail.test, [_site_admin_email]\nFrom: [your-name] [your-email]\nSubject: [your-subject]\n\n[your-message]\nReply-To: [your-email]\nCc: rcnry.cf7cc@mail.test\nBcc: rcnry.cf7bcc@mail.test\n\n\n\n\n[_site_title] \"[your-subject]\"\n[_site_title] <rcnry.cf7sender2@mail.test>\n[your-email], rcnry.cf7to2@mail.test\nThanks for your message:\n[your-message]\nReply-To: rcnry.cf7reply@mail.test\n\n\n\nThank you for your message. It has been sent.\nThere was an error trying to send your message.\nflamingo_email: \"[your-email]\"\nflamingo_name: \"[your-name]\"\nflamingo_subject: \"[your-subject]\"','Kcnry contact form','','publish','closed','closed','','kcnry-contact-form','','','2026-12-01 10:00:00','2026-12-01 10:00:00','',0,'https://kcnry-forms.test/?post_type=wpcf7_contact_form&p=300',0,'wpcf7_contact_form','',0),(310,23,'2026-12-01 10:00:00','2026-12-01 10:00:00','Rcnry-Ada Rcnry-Lovelace rcnry.ada@mail.test Rcnry question about my order Rcnry: my parcel went to the wrong door','Rcnry question about my order','','publish','closed','closed','','rcnry-question-about-my-order','','','2026-12-01 10:00:00','2026-12-01 10:00:00','',0,'https://kcnry-forms.test/?post_type=flamingo_inbound&p=310',0,'flamingo_inbound','',0),(320,0,'2026-12-01 10:00:00','2026-12-01 10:00:00','rcnry.ada@mail.test\nRcnry-Ada Rcnry-Lovelace','rcnry.ada@mail.test','','publish','closed','closed','','rcnry-ada-mail-test','','','2026-12-01 10:00:00','2026-12-01 10:00:00','',0,'https://kcnry-forms.test/?post_type=flamingo_contact&p=320',0,'flamingo_contact','',0),(400,23,'2026-12-01 10:00:00','2026-12-01 10:00:00','','','','publish','closed','closed','','400','','','2026-12-01 10:00:00','2026-12-01 10:00:00','',0,'https://kcnry-forms.test/?post_type=nf_sub&p=400',0,'nf_sub','',0);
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
INSERT INTO `wp_usermeta` VALUES (3001,1,'nickname','rcnry_admin'),(3002,1,'first_name','Rcnry-Admin'),(3003,1,'last_name','Rcnry-Boss'),(3004,1,'wp_capabilities','a:1:{s:13:\"administrator\";b:1;}'),(3005,23,'nickname','rcnry_ada'),(3006,23,'first_name','Rcnry-Ada'),(3007,23,'last_name','Rcnry-Lovelace'),(3008,23,'wp_capabilities','a:1:{s:10:\"subscriber\";b:1;}');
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
INSERT INTO `wp_users` VALUES (1,'rcnry_admin','$P$Brcnry-admin.pass','rcnry-admin','rcnry.admin@mail.test','','2020-01-02 03:04:05','',0,'Rcnry Admin Display'),(23,'rcnry_ada','$P$Brcnry-ada.pass','rcnry-ada','rcnry.ada@mail.test','','2026-10-15 08:00:00','',0,'Rcnry Ada Display');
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
INSERT INTO `wp_wc_order_addresses` VALUES (1,101,'billing','Rcnry-Ada','Rcnry-Lovelace','','12 Rcnry Road','Flat Rcnry 3','Rcnry-Cambridge','','CB1 2AB','GB','rcnry.ada@mail.test','+1 201-555-0142');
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
INSERT INTO `wp_wc_orders` VALUES (101,'wc-processing','GBP','shop_order',0.00000000,10.00000000,23,'rcnry.ada@mail.test','2026-12-01 10:00:00','2026-12-01 10:00:00',0,'bacs','Direct bank transfer','','192.0.2.10','Mozilla/5.0 rcnry-woo-ua','');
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
INSERT INTO `wp_wpforms_entries` VALUES (1,100,12,23,'','',1,0,'{\"1\":{\"name\":\"Name\",\"value\":\"Rcnry-Ada Rcnry-Lovelace\",\"id\":1,\"type\":\"name\",\"first\":\"Rcnry-Ada\",\"middle\":\"\",\"last\":\"Rcnry-Lovelace\"},\"2\":{\"name\":\"Email\",\"value\":\"rcnry.ada@mail.test\",\"id\":2,\"type\":\"email\"},\"3\":{\"name\":\"Phone\",\"value\":\"+1 201-555-0142\",\"id\":3,\"type\":\"phone\"},\"4\":{\"name\":\"Address\",\"value\":\"12 Rcnry Road\\nFlat Rcnry 3\\nRcnry-Cambridge CB1 2AB\\nUnited Kingdom\",\"id\":4,\"type\":\"address\",\"address1\":\"12 Rcnry Road\",\"address2\":\"Flat Rcnry 3\",\"city\":\"Rcnry-Cambridge\",\"state\":\"\",\"postal\":\"CB1 2AB\",\"country\":\"GB\"},\"5\":{\"name\":\"Caf\\u00e9 message\",\"value\":\"Rcnry: the caf\\u00e9 order was late\",\"id\":5,\"type\":\"textarea\"},\"6\":{\"name\":\"CV\",\"value\":\"https:\\/\\/kcnry-forms.test\\/wp-content\\/uploads\\/wpforms\\/100-kcnryhash\\/rcnry-ada-cv-67b6d7f9cacf5b3f71714bae64529a31.pdf\",\"file\":\"rcnry-ada-cv-67b6d7f9cacf5b3f71714bae64529a31.pdf\",\"file_original\":\"Rcnry Ada CV.pdf\",\"file_user_name\":\"Rcnry Ada CV.pdf\",\"ext\":\"pdf\",\"attachment_id\":0,\"protection_hash\":\"rcnryprotect00000000000000000001\",\"id\":6,\"type\":\"file-upload\"},\"7\":{\"name\":\"Photos\",\"value\":\"https:\\/\\/kcnry-forms.test\\/wp-content\\/uploads\\/wpforms\\/100-kcnryhash\\/rcnry-photo-one-5f2a1c.jpg\\nhttps:\\/\\/kcnry-forms.test\\/wp-content\\/uploads\\/wpforms\\/100-kcnryhash\\/rcnry-photo-two-5f2a1d.jpg\",\"value_raw\":[{\"value\":\"https:\\/\\/kcnry-forms.test\\/wp-content\\/uploads\\/wpforms\\/100-kcnryhash\\/rcnry-photo-one-5f2a1c.jpg\",\"file\":\"rcnry-photo-one-5f2a1c.jpg\",\"file_original\":\"Rcnry photo one.jpg\",\"file_user_name\":\"Rcnry photo one.jpg\",\"ext\":\"jpg\",\"attachment_id\":0,\"protection_hash\":\"rcnryprotect-wpph1\"},{\"value\":\"https:\\/\\/kcnry-forms.test\\/wp-content\\/uploads\\/wpforms\\/100-kcnryhash\\/rcnry-photo-two-5f2a1d.jpg\",\"file\":\"rcnry-photo-two-5f2a1d.jpg\",\"file_original\":\"Rcnry photo two.jpg\",\"file_user_name\":\"Rcnry photo two.jpg\",\"ext\":\"jpg\",\"attachment_id\":0,\"protection_hash\":\"rcnryprotect-wpph2\"}],\"id\":7,\"type\":\"file-upload\"},\"8\":{\"name\":\"Password\",\"value\":\"rcnry-pass-0001\",\"id\":8,\"type\":\"password\"},\"9\":{\"name\":\"Plan\",\"value\":\"Kcnry Gold\",\"value_raw\":\"kcnry-gold\",\"id\":9,\"type\":\"select\"},\"10\":{\"name\":\"Date\",\"value\":\"12\\/01\\/2026\",\"date\":\"12\\/01\\/2026\",\"time\":\"\",\"unix\":1764547200,\"id\":10,\"type\":\"date-time\"},\"11\":{\"name\":\"Card\",\"value\":\"Rcnry-Ada Rcnry-Lovelace\\nxxxx xxxx xxxx 6610\\nVisa\",\"id\":11,\"type\":\"credit-card\"},\"12\":{\"name\":\"Ref\",\"value\":\"Rcnry hidden campaign\",\"id\":12,\"type\":\"hidden\"},\"13\":{\"name\":\"Signature\",\"value\":\"https:\\/\\/kcnry-forms.test\\/wp-content\\/uploads\\/wpforms\\/100-kcnryhash\\/rcnry-signature-5f2a1e.png\",\"id\":13,\"type\":\"signature\"},\"14\":{\"name\":\"Seats\",\"value\":\"3\",\"id\":14,\"type\":\"number\"},\"15\":{\"name\":\"Rating\",\"value\":\"5\",\"id\":15,\"type\":\"rating\"},\"16\":{\"name\":\"Emergency contact\",\"value\":\"Rcnry-Eve Rcnry-Contact\",\"id\":16,\"type\":\"name\",\"first\":\"Rcnry-Eve\",\"middle\":\"\",\"last\":\"Rcnry-Contact\"},\"17\":{\"name\":\"Company\",\"value\":\"Rcnry Analytics Ltd\",\"id\":17,\"type\":\"text\"},\"18\":{\"name\":\"About you\",\"value\":\"Rcnry writes about her day\",\"id\":18,\"type\":\"richtext\"},\"19\":{\"name\":\"Stripe card\",\"value\":\"Rcnry-Ada Rcnry-Lovelace\\nVisa ending 4242\",\"id\":19,\"type\":\"stripe-credit-card\"}}','','2026-12-01 10:00:00','2026-12-01 10:00:00','192.0.2.10','Mozilla/5.0 rcnry-wp-ua','rcnry-0000-4000-8000-000000000001',1);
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
INSERT INTO `wp_wpforms_entry_fields` VALUES (1,1,100,1,'Rcnry-Ada Rcnry-Lovelace','2026-12-01 10:00:00'),(2,1,100,2,'rcnry.ada@mail.test','2026-12-01 10:00:00'),(3,1,100,3,'+1 201-555-0142','2026-12-01 10:00:00'),(4,1,100,4,'12 Rcnry Road\nFlat Rcnry 3\nRcnry-Cambridge CB1 2AB\nUnited Kingdom','2026-12-01 10:00:00'),(5,1,100,5,'Rcnry: the café order was late','2026-12-01 10:00:00'),(6,1,100,6,'https://kcnry-forms.test/wp-content/uploads/wpforms/100-kcnryhash/rcnry-ada-cv-67b6d7f9cacf5b3f71714bae64529a31.pdf','2026-12-01 10:00:00'),(7,1,100,7,'https://kcnry-forms.test/wp-content/uploads/wpforms/100-kcnryhash/rcnry-photo-one-5f2a1c.jpg\nhttps://kcnry-forms.test/wp-content/uploads/wpforms/100-kcnryhash/rcnry-photo-two-5f2a1d.jpg','2026-12-01 10:00:00'),(8,1,100,8,'rcnry-pass-0001','2026-12-01 10:00:00'),(9,1,100,9,'Kcnry Gold','2026-12-01 10:00:00'),(10,1,100,10,'12/01/2026','2026-12-01 10:00:00'),(11,1,100,11,'Rcnry-Ada Rcnry-Lovelace\nxxxx xxxx xxxx 6610\nVisa','2026-12-01 10:00:00'),(12,1,100,12,'Rcnry hidden campaign','2026-12-01 10:00:00'),(13,1,100,13,'https://kcnry-forms.test/wp-content/uploads/wpforms/100-kcnryhash/rcnry-signature-5f2a1e.png','2026-12-01 10:00:00'),(14,1,100,14,'3','2026-12-01 10:00:00'),(15,1,100,15,'5','2026-12-01 10:00:00'),(16,1,100,16,'Rcnry-Eve Rcnry-Contact','2026-12-01 10:00:00'),(17,1,100,17,'Rcnry Analytics Ltd','2026-12-01 10:00:00'),(18,1,100,18,'Rcnry writes about her day','2026-12-01 10:00:00'),(19,1,100,19,'Rcnry-Ada Rcnry-Lovelace\nVisa ending 4242','2026-12-01 10:00:00'),(20,1,100,99,'Rcnry answer to a deleted question','2026-12-01 10:00:00');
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
INSERT INTO `wp_wpforms_entry_meta` VALUES (1,1,100,1,'','note','Rcnry called about the refund by phone','2026-12-01 10:00:00'),(2,1,100,0,'','log','Kcnry entry viewed','2026-12-01 10:00:00'),(3,1,100,0,'','page_url','https://kcnry-forms.test/contact/','2026-12-01 10:00:00'),(4,1,100,0,'','url_referer','https://kcnry-search.test/','2026-12-01 10:00:00');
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
INSERT INTO `wp_wpforms_file_restrictions` VALUES (1,100,6,'$P$Brcnry-restrict-0001','a:1:{s:23:\"user_roles_restrictions\";a:1:{i:0;s:13:\"administrator\";}}');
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
INSERT INTO `wp_wpforms_logs` VALUES (1,'Kcnry spam entry','Array\n(\n    [email] =&gt; rcnry.ada@mail.test\n    [name] =&gt; Rcnry-Ada\n)','spam','2026-12-01 10:00:00',100,1,0);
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
INSERT INTO `wp_wpforms_payment_meta` VALUES (1,1,'customer_name','Rcnry-Ada Rcnry-Lovelace'),(2,1,'customer_email','rcnry.ada@mail.test'),(3,1,'credit_card_name','Rcnry-Ada Rcnry-Lovelace'),(4,1,'credit_card_last4','6610'),(5,1,'credit_card_expires','12/2029'),(6,1,'credit_card_method','card'),(7,1,'method_type','card'),(8,1,'fields','{\"1\":{\"name\":\"Name\",\"value\":\"Rcnry-Ada Rcnry-Lovelace\",\"id\":1,\"type\":\"name\",\"first\":\"Rcnry-Ada\",\"middle\":\"\",\"last\":\"Rcnry-Lovelace\"},\"2\":{\"name\":\"Email\",\"value\":\"rcnry.ada@mail.test\",\"id\":2,\"type\":\"email\"},\"3\":{\"name\":\"Phone\",\"value\":\"+1 201-555-0142\",\"id\":3,\"type\":\"phone\"},\"8\":{\"name\":\"Password\",\"value\":\"rcnry-pass-0001\",\"id\":8,\"type\":\"password\"},\"17\":{\"name\":\"Company\",\"value\":\"Rcnry Analytics Ltd\",\"id\":17,\"type\":\"text\"}}'),(9,1,'ip_address','192.0.2.10'),(10,1,'user_agent','Mozilla/5.0 rcnry-wp-ua'),(11,1,'user_uuid','rcnry-0000-4000-8000-000000000001'),(12,1,'user_id','23'),(13,1,'coupon_id','0'),(14,1,'log','[{\"value\":\"Kcnry payment completed\",\"date\":\"2026-12-01 10:00:00\"}]'),(15,2,'payer_email','rcnry.ada@mail.test'),(16,2,'payer_name','Rcnry-Ada Rcnry-Lovelace'),(17,2,'paypal_email','rcnry.adapp@mail.test'),(18,2,'venmo_username','rcnry-ada-venmo'),(19,2,'country_code','GB'),(20,2,'paypal_order_id','KCNRYPPWP02');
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
INSERT INTO `wp_wpforms_payments` VALUES (1,100,'completed',10.00000000,0.00000000,10.00000000,'GBP',1,'stripe','one-time','live','pi_kcnryWp01','cus_kcnryWp01','','','Rcnry-Ada Rcnry-Lovelace','2026-12-01 10:00:00','2026-12-01 10:00:00',1),(2,100,'completed',5.00000000,0.00000000,5.00000000,'GBP',1,'paypal_commerce','one-time','live','KCNRYPPWP02','','','','rcnry.ada@mail.test','2026-12-01 10:00:00','2026-12-01 10:00:00',1);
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
INSERT INTO `wp_wpforms_protected_files` VALUES (1,1,100,1,'rcnryprotect00000000000000000001','rcnry-ada-cv-67b6d7f9cacf5b3f71714bae64529a31.pdf','2026-12-01 10:00:00');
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
INSERT INTO `wp_wpforms_tasks_meta` VALUES (1,'wpforms_process_entry_emails_meta','eyJ0byI6InJjbnJ5LmFkYUBtYWlsLnRlc3QiLCJzdWJqZWN0IjoiWW91ciBlbnRyeSIsIm1lc3NhZ2UiOiJSY25yeS1BZGEgd3JvdGUifQ==','2026-12-01 10:00:00');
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
