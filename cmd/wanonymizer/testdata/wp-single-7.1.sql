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
-- Table structure for table `hand_users`
--

DROP TABLE IF EXISTS `hand_users`;
CREATE TABLE `hand_users` (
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

--
-- Dumping data for table `hand_users`
--

LOCK TABLES `hand_users` WRITE;
/*!40000 ALTER TABLE `hand_users` DISABLE KEYS */;
INSERT INTO `hand_users` VALUES (21,'rcnry_hand_one','$P$Brcnry-hand-one-nice.pass','rcnry-hand-one-nice','rcnry.hand.one@mail.test','https://rcnry-hand-one-nice.test','2020-01-02 03:04:05','',0,'Rcnry Hand One Display'),(22,'rcnry_hand_two','$P$Brcnry-hand-two-nice.pass','rcnry-hand-two-nice','rcnry.hand.two@mail.test','https://rcnry-hand-two-nice.test','2020-01-02 03:04:05','1700000021:rcnry-hand-key',0,'Rcnry Hand Two Display');
/*!40000 ALTER TABLE `hand_users` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `hand_usermeta`
--

DROP TABLE IF EXISTS `hand_usermeta`;
CREATE TABLE `hand_usermeta` (
  `umeta_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint unsigned NOT NULL DEFAULT '0',
  `meta_key` varchar(255) DEFAULT NULL,
  `meta_value` longtext,
  PRIMARY KEY (`umeta_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `hand_usermeta`
--

LOCK TABLES `hand_usermeta` WRITE;
/*!40000 ALTER TABLE `hand_usermeta` DISABLE KEYS */;
INSERT INTO `hand_usermeta` VALUES (201,21,'session_tokens','a:1:{s:9:\"xcnryhash\";a:4:{s:10:\"expiration\";i:1700000000;s:2:\"ip\";s:9:\"10.0.0.21\";s:2:\"ua\";s:8:\"xcnry-ua\";s:5:\"login\";i:1699990000;}}'),(202,21,'nickname','rcnry_hand_one'),(203,21,'first_name','Rcnry-Hone'),(204,21,'last_name','Rcnry-Hlast'),(205,21,'hand_capabilities','a:1:{s:13:\"administrator\";b:1;}'),(206,22,'nickname','rcnry hand two nick'),(207,22,'hand_user_level','0');
/*!40000 ALTER TABLE `hand_usermeta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `hand_comments`
--

DROP TABLE IF EXISTS `hand_comments`;
CREATE TABLE `hand_comments` (
  `comment_ID` bigint unsigned NOT NULL AUTO_INCREMENT,
  `comment_post_ID` bigint unsigned NOT NULL DEFAULT '0',
  `comment_author` tinytext NOT NULL,
  `comment_author_email` varchar(100) NOT NULL DEFAULT '',
  `comment_author_url` varchar(200) NOT NULL DEFAULT '',
  `comment_author_IP` varchar(100) NOT NULL DEFAULT '',
  `comment_date` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `comment_date_gmt` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `comment_content` varchar(20) NOT NULL DEFAULT '',
  `comment_karma` int NOT NULL DEFAULT '0',
  `comment_approved` varchar(20) NOT NULL DEFAULT '1',
  `comment_agent` varchar(255) NOT NULL DEFAULT '',
  `comment_type` varchar(20) NOT NULL DEFAULT 'comment',
  `comment_parent` bigint unsigned NOT NULL DEFAULT '0',
  `user_id` bigint unsigned NOT NULL DEFAULT '0',
  PRIMARY KEY (`comment_ID`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `hand_comments`
--

LOCK TABLES `hand_comments` WRITE;
/*!40000 ALTER TABLE `hand_comments` DISABLE KEYS */;
INSERT INTO `hand_comments` VALUES (31,1,'Rcnry Hand One Display','rcnry.hand.one@mail.test','https://rcnry-hand-one.test','172.16.9.9','2026-11-02 10:00:00','2026-11-02 10:00:00','èèèèèèèèèèèèèèèèèèèè',0,'1','rcnry-agent-hand','comment',0,21),(32,1,'Rcnry Guest One','rcnry.guest@mail.test','','172.16.5.4','2026-11-02 10:00:00','2026-11-02 10:00:00','Rcnry short',0,'1','','comment',0,0);
/*!40000 ALTER TABLE `hand_comments` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_acme_leads`
--

DROP TABLE IF EXISTS `wp_acme_leads`;
CREATE TABLE `wp_acme_leads` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `full_name` varchar(100) NOT NULL DEFAULT '',
  `contact_email` varchar(100) NOT NULL DEFAULT '',
  `billing_phone` varchar(20) NOT NULL DEFAULT '',
  `client_ip` varchar(45) NOT NULL DEFAULT '',
  `api_token` varchar(100) DEFAULT NULL,
  `city` varchar(60) NOT NULL DEFAULT '',
  `message` text NOT NULL,
  `fields` longtext,
  `form_json` longtext,
  `score` int NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `wp_acme_leads`
--

LOCK TABLES `wp_acme_leads` WRITE;
/*!40000 ALTER TABLE `wp_acme_leads` DISABLE KEYS */;
INSERT INTO `wp_acme_leads` VALUES (1,'Scnry Mario Rossi','scnry mario at scnry-mail','5550100','n/a','Scnry-token-77','Scnryville','Hi, I am at scnry.mario@scnry-mail.it, call +39 312 345 6789 or 020 7946 0123, from 93.184.216.34 and 2a00:1450:4001:82a::200e; key @@token-stripe@@ ok. Kcnry order #10234 of 2026-11-30, v1.2.3.4, 19.99 EUR.','a:3:{s:10:\"first_name\";s:11:\"Scnry Mario\";s:5:\"notes\";s:54:\"It\'s scnry.lead@scnry-mail.it, \"call\" +39 312 345 6789\";s:3:\"age\";i:41;}','{\"contact\":{\"reply_to\":\"scnry.json@scnry-mail.it\",\"numbers\":[\"+39 312 345 6789\",\"n/a\"]},\"last_name\":\"Scnry Rossi\",\"seen_from\":\"8.8.4.4\",\"note\":\"Kcnry plain \\u00e9\"}',7),(2,'','','','',NULL,'','Kcnry negatives: v1.2.3.4, 1700000000, Order #10234, 30/11/2026, €1,234.56, 90210, 550e8400-e29b-41d4-a716-446655440000, d41d8cd98f00b204e9800998ecf8427e, a1b2c3d4e5, $P$BkM3Z9qL2x7Yw4Rn8Tc1Vb6Hd5Fg0Js., redis 127.0.0.1, mail kcnry@example.com, kcnry@mail.test','a:1:{s:5:\"phone\";s:99:\"short\";}','{not json, mail scnry.text@scnry-mail.it}',0);
/*!40000 ALTER TABLE `wp_acme_leads` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_acme_orders`
--

DROP TABLE IF EXISTS `wp_acme_orders`;
CREATE TABLE `wp_acme_orders` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `buyer_email` varchar(100) NOT NULL DEFAULT '',
  `note` text,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `wp_acme_orders`
--

LOCK TABLES `wp_acme_orders` WRITE;
/*!40000 ALTER TABLE `wp_acme_orders` DISABLE KEYS */;
INSERT INTO `wp_acme_orders` VALUES (1,'xcnry.buyer.one@mail.test','xcnry order note'),(2,'xcnry.buyer.two@mail.test',NULL);
/*!40000 ALTER TABLE `wp_acme_orders` ENABLE KEYS */;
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

--
-- Dumping data for table `wp_commentmeta`
--

LOCK TABLES `wp_commentmeta` WRITE;
/*!40000 ALTER TABLE `wp_commentmeta` DISABLE KEYS */;
INSERT INTO `wp_commentmeta` VALUES (1,1,'akismet_result','xcnry-false'),(2,2,'_wp_trash_meta_status','0'),(3,3,'_wp_trash_meta_time','1700000000'),(4,4,'_wp_note_status','resolved'),(5,4,'akismet_history','a:3:{s:4:\"time\";i:1700000000;s:5:\"event\";s:15:\"xcnry-check-ham\";s:4:\"user\";s:9:\"xcnry_mod\";}'),(6,1,'acme_seen_from','151.101.1.69');
/*!40000 ALTER TABLE `wp_commentmeta` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_comments`
--

DROP TABLE IF EXISTS `wp_comments`;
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

--
-- Dumping data for table `wp_comments`
--

LOCK TABLES `wp_comments` WRITE;
/*!40000 ALTER TABLE `wp_comments` DISABLE KEYS */;
INSERT INTO `wp_comments` VALUES (1,1,'Rcnry Admin Display','rcnry.admin@mail.test','https://rcnry-admin.test','172.16.5.4','2026-11-02 10:00:00','2026-11-02 10:00:00','Rcnry first comment body.',0,'1','Mozilla/5.0 rcnry-agent','comment',0,1),(2,1,'Rcnry Guest One','RCNRY.Admin@Mail.TEST','','172.16.5.4','2026-11-02 10:00:00','2026-11-02 10:00:00','Perché così? Ünïcödé — rcnry 🙂 body',0,'1','','comment',0,0),(3,1,'Rcnry Guest One','rcnry.guest@mail.test','http://rcnry-guest.test/path','fd00:1234::abcd','2026-11-02 10:00:00','2026-11-02 10:00:00','',0,'1','rcnry agent 2','comment',0,0),(4,2,'Rcnry Editor Display','rcnry.editor@mail.test','','fd00:1234::abcd','2026-11-02 10:00:00','2026-11-02 10:00:00','Rcnry line one\nIt\'s \"quoted\" \\ back\r\nend',0,'1','rcnry-agent-4','comment',0,2),(5,2,'Rcnry Orphan Author','rcnry.orphan@mail.test','https://rcnry-orphan.test','10.9.8.7','2026-11-02 10:00:00','2026-11-02 10:00:00','Rcnry orphan says hi',0,'1','rcnry-agent-5','comment',0,9),(6,2,'Rcnry Pingback Site','','https://rcnry-ping.test/post','172.16.5.5','2026-11-02 10:00:00','2026-11-02 10:00:00','Rcnry ping excerpt [&#8230;]',0,'1','WordPress/7.1.5; rcnry','pingback',0,0),(7,1,'Rcnry Requester','rcnry.requester@mail.test','','172.16.5.6','2026-11-02 10:00:00','2026-11-02 10:00:00','Rcnry please export my data',0,'1','','comment',0,0);
/*!40000 ALTER TABLE `wp_comments` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_links`
--

DROP TABLE IF EXISTS `wp_links`;
CREATE TABLE `wp_links` (
  `link_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `link_url` varchar(255) NOT NULL DEFAULT '',
  `link_name` varchar(255) NOT NULL DEFAULT '',
  `link_image` varchar(255) NOT NULL DEFAULT '',
  `link_target` varchar(25) NOT NULL DEFAULT '',
  `link_description` varchar(255) NOT NULL DEFAULT '',
  `link_visible` varchar(20) NOT NULL DEFAULT 'Y',
  `link_owner` bigint unsigned NOT NULL DEFAULT '1',
  `link_rating` int NOT NULL DEFAULT '0',
  `link_updated` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `link_rel` varchar(255) NOT NULL DEFAULT '',
  `link_notes` mediumtext NOT NULL,
  `link_rss` varchar(255) NOT NULL DEFAULT '',
  `acme_rating` varchar(20) DEFAULT NULL,
  PRIMARY KEY (`link_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `wp_links`
--

LOCK TABLES `wp_links` WRITE;
/*!40000 ALTER TABLE `wp_links` DISABLE KEYS */;
INSERT INTO `wp_links` VALUES (1,'https://kcnry-friend-1.test','Kcnry Friend 1','','_blank','kcnry description','Y',1,0,'0000-00-00 00:00:00','friend','Rcnry private note about a friend\nline two','','a@scnry-mail.it'),(2,'https://kcnry-friend-2.test','Kcnry Friend 2','','_blank','kcnry description','Y',1,0,'0000-00-00 00:00:00','friend','','','kcnry-rating-2');
/*!40000 ALTER TABLE `wp_links` ENABLE KEYS */;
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

--
-- Dumping data for table `wp_options`
--

LOCK TABLES `wp_options` WRITE;
/*!40000 ALTER TABLE `wp_options` DISABLE KEYS */;
INSERT INTO `wp_options` VALUES (1,'auth_key','xcnry-auth-key-0123','on'),(2,'siteurl','https://kcnry-site.test','on'),(3,'home','https://kcnry-site.test','on'),(4,'blogname','Kcnry Blog','on'),(5,'blogdescription','Kcnry tagline','on'),(6,'users_can_register','0','on'),(7,'admin_email','rcnry.admin@mail.test','on'),(8,'start_of_week','1','on'),(9,'use_balanceTags','0','on'),(10,'use_smilies','1','on'),(11,'require_name_email','1','on'),(12,'comments_notify','1','on'),(13,'posts_per_rss','10','on'),(14,'rss_use_excerpt','0','on'),(15,'mailserver_url','mail.example.com','on'),(16,'mailserver_login','rcnry.mailbox@mail.test','on'),(17,'mailserver_pass','xcnry-mail-pass','on'),(18,'mailserver_port','110','on'),(19,'default_category','1','on'),(20,'default_comment_status','open','on'),(21,'default_ping_status','open','on'),(22,'default_pingback_flag','1','on'),(23,'posts_per_page','10','on'),(24,'date_format','F j, Y','on'),(25,'time_format','g:i a','on'),(26,'links_updated_date_format','F j, Y g:i a','on'),(27,'comment_moderation','0','on'),(28,'moderation_notify','1','on'),(29,'permalink_structure','/%year%/%monthnum%/%postname%/','on'),(30,'rewrite_rules','a:1:{s:9:\"^kcnry/?$\";s:17:\"index.php?kcnry=1\";}','on'),(31,'hack_file','0','on'),(32,'blog_charset','UTF-8','on'),(33,'moderation_keys','rcnry spam word\n10.1.1.1\nrcnry@bad.test','off'),(34,'active_plugins','a:1:{i:0;s:13:\"acme/acme.php\";}','on'),(35,'category_base','','on'),(36,'ping_sites','https://rpc.pingomatic.com/','on'),(37,'comment_max_links','2','on'),(38,'gmt_offset','0','on'),(39,'default_email_category','1','on'),(40,'recently_edited','','on'),(41,'template','twentytwentyfive','on'),(42,'stylesheet','twentytwentyfive','on'),(43,'comment_registration','0','on'),(44,'html_type','text/html','on'),(45,'use_trackback','0','on'),(46,'default_role','subscriber','on'),(47,'db_version','60421','on'),(48,'uploads_use_yearmonth_folders','1','on'),(49,'upload_path','','on'),(50,'blog_public','1','on'),(51,'default_link_category','2','on'),(52,'show_on_front','posts','on'),(53,'tag_base','','on'),(54,'show_avatars','1','on'),(55,'avatar_rating','G','on'),(56,'upload_url_path','','on'),(57,'thumbnail_size_w','150','on'),(58,'thumbnail_size_h','150','on'),(59,'thumbnail_crop','1','on'),(60,'medium_size_w','300','on'),(61,'medium_size_h','300','on'),(62,'avatar_default','mystery','on'),(63,'large_size_w','1024','on'),(64,'large_size_h','1024','on'),(65,'image_default_link_type','none','on'),(66,'image_default_size','','on'),(67,'image_default_align','','on'),(68,'close_comments_for_old_posts','0','on'),(69,'close_comments_days_old','14','on'),(70,'thread_comments','1','on'),(71,'thread_comments_depth','5','on'),(72,'page_comments','0','on'),(73,'comments_per_page','50','on'),(74,'default_comments_page','newest','on'),(75,'comment_order','asc','on'),(76,'sticky_posts','a:1:{i:0;i:1;}','on'),(77,'widget_categories','a:2:{i:2;a:1:{s:5:\"title\";s:10:\"Kcnry cats\";}s:12:\"_multiwidget\";i:1;}','on'),(78,'widget_text','a:2:{i:2;a:3:{s:5:\"title\";s:10:\"Kcnry text\";s:4:\"text\";s:39:\"Kcnry widget scnry.widget@scnry-mail.it\";s:6:\"filter\";b:1;}s:12:\"_multiwidget\";i:1;}','on'),(79,'widget_rss','a:1:{s:12:\"_multiwidget\";i:1;}','on'),(80,'uninstall_plugins','a:0:{}','on'),(81,'timezone_string','Europe/Rome','on'),(82,'page_for_posts','0','on'),(83,'page_on_front','0','on'),(84,'default_post_format','0','on'),(85,'link_manager_enabled','0','on'),(86,'finished_splitting_shared_terms','1','on'),(87,'site_icon','0','on'),(88,'medium_large_size_w','768','on'),(89,'medium_large_size_h','0','on'),(90,'wp_page_for_privacy_policy','3','on'),(91,'show_comments_cookies_opt_in','1','on'),(92,'admin_email_lifespan','1716000000','on'),(93,'disallowed_keys','rcnry spam word\n10.1.1.1\nrcnry@bad.test','off'),(94,'comment_previously_approved','1','on'),(95,'auto_plugin_theme_update_emails','a:0:{}','on'),(96,'auto_update_core_dev','enabled','on'),(97,'auto_update_core_minor','enabled','on'),(98,'auto_update_core_major','enabled','on'),(99,'wp_force_deactivated_plugins','a:0:{}','on'),(100,'wp_attachment_pages_enabled','0','on'),(101,'wp_notes_notify','1','on'),(102,'initial_db_version','60421','on'),(103,'fresh_site','0','on'),(104,'WPLANG','','on'),(105,'db_upgraded','','on'),(106,'widget_block','a:2:{i:2;a:1:{s:7:\"content\";s:25:\"<!-- wp:search /--> kcnry\";}s:12:\"_multiwidget\";i:1;}','on'),(107,'widget_custom_html','a:1:{s:12:\"_multiwidget\";i:1;}','on'),(108,'widget_recent-posts','a:1:{s:12:\"_multiwidget\";i:1;}','on'),(109,'widget_media_image','a:1:{s:12:\"_multiwidget\";i:1;}','on'),(110,'sidebars_widgets','a:3:{s:19:\"wp_inactive_widgets\";a:0:{}s:9:\"sidebar-1\";a:1:{i:0;s:7:\"block-2\";}s:13:\"array_version\";i:3;}','on'),(111,'wp_user_roles','a:2:{s:13:\"administrator\";a:2:{s:4:\"name\";s:13:\"Administrator\";s:12:\"capabilities\";a:2:{s:13:\"switch_themes\";b:1;s:10:\"edit_posts\";b:1;}}s:10:\"subscriber\";a:2:{s:4:\"name\";s:10:\"Subscriber\";s:12:\"capabilities\";a:1:{s:4:\"read\";b:1;}}}','on'),(112,'cron','a:2:{i:1700000000;a:1:{s:16:\"wp_version_check\";a:1:{s:32:\"40cd750bba9870f18aada2478b24840a\";a:3:{s:8:\"schedule\";s:10:\"twicedaily\";s:4:\"args\";a:0:{}s:8:\"interval\";i:43200;}}}s:7:\"version\";i:2;}','on'),(113,'theme_mods_twentytwentyfive','a:1:{s:18:\"custom_css_post_id\";i:-1;}','on'),(114,'current_theme','Twenty Twenty-Five','on'),(115,'wp_calendar_block_has_published_posts','1','on'),(116,'core_updater.lock','1700000000','on'),(117,'auto_updater.lock','1700000000','on'),(118,'can_compress_scripts','1','on'),(119,'finished_updating_comment_type','1','on'),(120,'theme_switched','','on'),(121,'nav_menu_options','a:2:{i:0;b:0;s:8:\"auto_add\";a:0:{}}','on'),(122,'dashboard_widget_options','a:1:{s:17:\"dashboard_primary\";a:1:{s:5:\"items\";i:2;}}','on'),(123,'https_detection_errors','a:0:{}','on'),(124,'new_admin_email','rcnry.newadmin@mail.test','on'),(125,'auth_salt','xcnry-auth-salt','on'),(126,'secure_auth_key','xcnry-secure-auth-key','on'),(127,'secure_auth_salt','xcnry-secure-auth-salt','on'),(128,'logged_in_key','xcnry-logged-in-key','on'),(129,'logged_in_salt','xcnry-logged-in-salt','on'),(130,'nonce_key','xcnry-nonce-key','on'),(131,'nonce_salt','xcnry-nonce-salt','on'),(132,'secret_key','xcnry-secret-key','on'),(133,'recovery_mode_auth_key','xcnry-recovery-mode-auth-key','on'),(134,'recovery_mode_auth_salt','xcnry-recovery-mode-auth-salt','on'),(135,'recovery_keys','a:1:{s:10:\"xcnrytoken\";a:2:{s:10:\"hashed_key\";s:10:\"xcnry-hash\";s:10:\"created_at\";i:1700000000;}}','on'),(136,'adminhash','a:2:{s:4:\"hash\";s:10:\"xcnry-hash\";s:8:\"newemail\";s:19:\"xcnry.new@mail.test\";}','on'),(137,'auto_core_update_notified','a:4:{s:4:\"type\";s:7:\"success\";s:5:\"email\";s:24:\"xcnry.notified@mail.test\";s:7:\"version\";s:5:\"7.1.5\";s:9:\"timestamp\";i:1700000000;}','on'),(138,'ftp_credentials','a:3:{s:8:\"hostname\";s:14:\"xcnry-ftp.test\";s:8:\"username\";s:9:\"xcnry_ftp\";s:15:\"connection_type\";s:3:\"ftp\";}','on'),(139,'_transient_timeout_x','1700003600','on'),(140,'_transient_x','xcnry transient value','on'),(141,'_transient_doing_cron','1700000000.xcnry','on'),(142,'_site_transient_timeout_update_core','1700003600','on'),(143,'_site_transient_update_core','a:2:{s:7:\"updates\";a:0:{}s:5:\"xcnry\";s:1:\"x\";}','on'),(144,'_transient_timeout_dash_v2_88ae138922fe95674369b1cb3d215a2b','1700003600','on'),(145,'_transient_dash_v2_88ae138922fe95674369b1cb3d215a2b','<div>xcnry feed</div>','on'),(146,'acme_plugin_settings','a:2:{s:7:\"api_key\";s:13:\"xcnry-api-key\";s:5:\"owner\";s:21:\"xcnry.owner@mail.test\";}','on'),(147,'widget','xcnry looks like a widget','on'),(148,'acme_license_code','xcnry-license','on'),(149,'theme_switched_via_customizer','kcnry-1','off'),(150,'customize_stashed_theme_mods','a:1:{s:16:\"twentytwentyfive\";a:1:{s:5:\"kcnry\";s:5:\"kcnry\";}}','off'),(151,'https_migration_required','kcnry-0','off'),(152,'site_logo','kcnry-42','off'),(153,'stylesheet_root','/themes/kcnry','off'),(154,'template_root','/themes/kcnry','off'),(155,'recently_activated','a:1:{s:19:\"kcnry/kcnry-old.php\";i:1700000000;}','off'),(156,'auto_update_plugins','a:1:{i:0;s:15:\"kcnry/kcnry.php\";}','off'),(157,'auto_update_themes','a:1:{i:0;s:11:\"kcnry-theme\";}','off'),(158,'dismissed_update_core','a:1:{s:11:\"7.1.6|kcnry\";b:1;}','off'),(159,'recovery_mode_email_last_sent','kcnry-1700000000','off'),(160,'upgrade_500_was_gutenberg_active','kcnry-0','off'),(161,'category_children','a:1:{i:1;a:1:{i:0;s:5:\"kcnry\";}}','off'),(162,'user_count','kcnry-3','off'),(163,'_wp_suggested_policy_text_has_changed','kcnry-not-changed','off'),(164,'acme_smtp_settings','a:4:{s:4:\"host\";s:9:\"127.0.0.1\";s:4:\"port\";i:587;s:13:\"smtp_password\";s:13:\"Scnry-pass-77\";s:6:\"sender\";s:31:\"Shop <scnry.shop@scnry-mail.it>\";}','on'),(165,'acme_form_entries','[{\"message\":\"call 0044 20 7946 0123\",\"birth_date\":\"1980-01-31\"}]','off');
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
INSERT INTO `wp_postmeta` VALUES (1,10,'_export_data_raw','a:1:{s:5:\"about\";a:2:{s:11:\"group_label\";s:5:\"xcnry\";s:5:\"items\";a:1:{i:0;s:21:\"xcnry.admin@mail.test\";}}}'),(2,1,'_edit_lock','1700000000:1'),(3,1,'_edit_last','1'),(4,2,'_wp_page_template','default'),(5,1,'_thumbnail_id','5'),(6,5,'_wp_attached_file','2026/11/kcnry-photo.jpg'),(7,5,'_wp_attachment_image_alt','Kcnry alt text'),(8,5,'_wp_attachment_metadata','a:6:{s:5:\"width\";i:1200;s:6:\"height\";i:800;s:4:\"file\";s:23:\"2026/11/kcnry-photo.jpg\";s:8:\"filesize\";i:204800;s:5:\"sizes\";a:1:{s:9:\"thumbnail\";a:5:{s:4:\"file\";s:23:\"kcnry-photo-150x150.jpg\";s:5:\"width\";i:150;s:6:\"height\";i:150;s:9:\"mime-type\";s:10:\"image/jpeg\";s:8:\"filesize\";i:5120;}}s:10:\"image_meta\";a:12:{s:8:\"aperture\";s:3:\"2.8\";s:6:\"credit\";s:17:\"Rcnry Credit Zoë\";s:6:\"camera\";s:11:\"KCNRY-CAM 1\";s:7:\"caption\";s:56:\"Rcnry caption \"quoted\"; it\'s a } brace\nand a \\ backslash\";s:17:\"created_timestamp\";s:10:\"1700000000\";s:9:\"copyright\";s:18:\"© Rcnry Copyright\";s:12:\"focal_length\";s:2:\"35\";s:3:\"iso\";s:3:\"200\";s:13:\"shutter_speed\";s:5:\"0.004\";s:5:\"title\";s:18:\"Rcnry Title 日本\";s:11:\"orientation\";s:1:\"1\";s:8:\"keywords\";a:2:{i:0;s:12:\"rcnry-kw-one\";i:1;s:12:\"rcnry-kw-two\";}}}'),(9,6,'_wp_attachment_metadata','s:784:\"a:6:{s:5:\"width\";i:1200;s:6:\"height\";i:800;s:4:\"file\";s:23:\"2026/11/kcnry-photo.jpg\";s:8:\"filesize\";i:204800;s:5:\"sizes\";a:1:{s:9:\"thumbnail\";a:5:{s:4:\"file\";s:23:\"kcnry-photo-150x150.jpg\";s:5:\"width\";i:150;s:6:\"height\";i:150;s:9:\"mime-type\";s:10:\"image/jpeg\";s:8:\"filesize\";i:5120;}}s:10:\"image_meta\";a:12:{s:8:\"aperture\";s:3:\"2.8\";s:6:\"credit\";s:17:\"Rcnry Credit Zoë\";s:6:\"camera\";s:11:\"KCNRY-CAM 1\";s:7:\"caption\";s:56:\"Rcnry caption \"quoted\"; it\'s a } brace\nand a \\ backslash\";s:17:\"created_timestamp\";s:10:\"1700000000\";s:9:\"copyright\";s:18:\"© Rcnry Copyright\";s:12:\"focal_length\";s:2:\"35\";s:3:\"iso\";s:3:\"200\";s:13:\"shutter_speed\";s:5:\"0.004\";s:5:\"title\";s:18:\"Rcnry Title 日本\";s:11:\"orientation\";s:1:\"1\";s:8:\"keywords\";a:2:{i:0;s:12:\"rcnry-kw-one\";i:1;s:12:\"rcnry-kw-two\";}}}\";'),(10,7,'_wp_attachment_metadata','a:6:{s:5:\"width\";i:1200;s:6:\"height\";i:800;s:4:\"file\";s:23:\"2026/11/kcnry-photo.jpg\";s:8:\"filesize\";i:204800;s:5:\"sizes\";a:1:{s:9:\"thumbnail\";a:5:{s:4:\"file\";s:23:\"kcnry-photo-150x150.jpg\";s:5:\"width\";i:150;s:6:\"height\";i:150;s:9:\"mime-type\";s:10:\"image/jpeg\";s:8:\"filesize\";i:5120;}}s:10:\"image_meta\";a:12:{s:8:\"aperture\";s:3:\"2.8\";s:6:\"credit\";s:16:\"Rcnry Credit Zoë\";s:6:\"camera\";s:11:\"KCNRY-CAM 1\";s:7:\"caption\";s:56:\"Rcnry caption \"quoted\"; it\'s a } brace\nand a \\ backslash\";s:17:\"created_timestamp\";s:10:\"1700000000\";s:9:\"copyright\";s:18:\"© Rcnry Copyright\";s:12:\"focal_length\";s:2:\"35\";s:3:\"iso\";s:3:\"200\";s:13:\"shutter_speed\";s:5:\"0.004\";s:5:\"title\";s:18:\"Rcnry Title 日本\";s:11:\"orientation\";s:1:\"1\";s:8:\"keywords\";a:2:{i:0;s:12:\"rcnry-kw-one\";i:1;s:12:\"rcnry-kw-two\";}}}'),(11,8,'_wp_attachment_metadata','a:1:{s:10:\"image_meta\";C:6:\"Legacy\":9:{rcnry;dat}}'),(12,9,'_wp_attachment_metadata','a:6:{s:5:\"width\";i:1200;s:6:\"height\";i:800;s:4:\"file\";s:23:\"2026/11/kcnry-photo.jpg\";s:8:\"filesize\";i:204800;s:5:\"sizes\";a:1:{s:9:\"thumbnail\";a:5:{s:4:\"file\";s:23:\"kcnry-photo-150x150.jpg\";s:5:\"width\";i:150;s:6:\"height\";i:150;s:9:\"mime-type\";s:10:\"image/jpeg\";s:8:\"filesize\";i:5120;}}s:10:\"image_meta\";a:12:{s:8:\"aperture\";s:3:\"2.8\";s:6:\"credit\";s:17:\"Rcnry Credit Zoë\";s:6:\"camera\";s:11:\"KCNRY-CAM 1\";s:7:\"caption\";s:56:\"Rcnry caption \"quoted\"; it\'s a } brace\nand a \\ backslash\";s:17:\"created_timestamp\";s:10:\"1700000000\";s:9:\"copyright\";s:18:\"© Rcnry Copyright\";s:12:\"focal_length\";s:2:\"35\";s:3:\"iso\";s:3:\"200\";s:13:\"shutter_speed\";s:5:\"0.004\";s:5:\"title\";s:18:\"Rcnry Title 日本\";s:11:\"orientation\";s:1:\"1\";s:8:\"keywords\";a:2:{i:0;s:12:\"rcnry-kw-one\";i:1;s:12:\"rcnry-kw-two\";}}}rcnry-trailing'),(14,5,'_wp_attachment_backup_sizes','a:1:{s:9:\"full-orig\";a:3:{s:5:\"width\";i:2400;s:6:\"height\";i:1600;s:4:\"file\";s:15:\"kcnry-photo.jpg\";}}'),(15,11,'_menu_item_type','custom'),(16,11,'_menu_item_classes','a:1:{i:0;s:0:\"\";}'),(17,11,'_menu_item_url','https://kcnry-site.test/menu'),(18,1,'_wp_old_slug','kcnry-old-slug'),(19,1,'_wp_trash_meta_status','publish'),(20,1,'_encloseme','1'),(21,1,'enclosure','https://kcnry-site.test/a.mp3\n123\naudio/mpeg'),(22,1,'footnotes','[{\"content\":\"Kcnry note\",\"id\":\"f1\"}]'),(23,10,'_wp_user_request_confirmed_timestamp','1700000000'),(24,10,'_wp_user_notified','1'),(25,10,'_export_data_grouped','a:1:{s:5:\"xcnry\";s:6:\"export\";}'),(26,10,'_export_file_name','wp-personal-data-file-xcnry.zip'),(27,10,'_export_file_path','/var/www/xcnry/exports/file.zip'),(28,10,'_export_file_url','https://kcnry-site.test/exports/xcnry.zip'),(29,6,'_wp_attachment_metadata',''),(30,1,'acme_custom_field','xcnry custom value'),(31,10,'_wp_user_request_completed_timestamp','kcnry-1700000500'),(32,10,'_wp_admin_notified','kcnry-1'),(33,1,'_wp_old_date','kcnry-2026-10-01'),(34,1,'_wp_desired_post_slug','kcnry-desired-slug'),(35,1,'_wp_trash_meta_time','kcnry-1700000000'),(36,1,'_wp_trash_meta_comments_status','a:1:{i:1;s:5:\"kcnry\";}'),(37,1,'_pingme','kcnry-1'),(38,1,'_trackbackme','kcnry-1'),(39,5,'_wp_attachment_is_custom_header','kcnry-theme'),(40,5,'_wp_attachment_is_custom_background','kcnry-theme'),(41,5,'_wp_attachment_custom_header_last_used_twentytwentyfive','kcnry-1700000000'),(42,5,'_wp_attachment_context','kcnry-site-icon'),(43,5,'_wp_sideloaded_file','kcnry-1'),(44,29,'_wp_font_face_file','kcnry-font.woff2'),(45,5,'_cover_hash','kcnry-cover-hash'),(46,5,'_source_url','https://kcnry-source.test/photo.jpg'),(47,1,'_oembed_6c1e7ae9b3b1f8d0a4c2e5f7a9b0c1d2','<blockquote>kcnry embed</blockquote>'),(48,22,'_customize_changeset_uuid','kcnry-0f1e2d3c'),(49,22,'_customize_draft_post_name','kcnry-draft'),(50,22,'_customize_restore_dismissed','kcnry-1'),(51,22,'_starter_content_theme','kcnry-theme'),(52,2,'_wp_suggested_privacy_policy_content','a:1:{s:11:\"plugin_name\";s:5:\"kcnry\";}'),(53,25,'_wp_ignored_hooked_blocks','[\"kcnry/block\"]'),(54,24,'wp_pattern_sync_status','kcnry-unsynced'),(55,24,'origin','kcnry-theme'),(56,24,'is_wp_suggestion','kcnry-1'),(57,1,'_format_link_url','https://kcnry-link.test/'),(58,31,'_wp_attached_file','2026/11/kcnry-song.mp3'),(59,31,'_wp_attachment_metadata','a:29:{s:10:\"dataformat\";s:3:\"mp3\";s:8:\"channels\";i:2;s:11:\"sample_rate\";i:44100;s:7:\"bitrate\";i:320000;s:11:\"channelmode\";s:12:\"joint stereo\";s:12:\"bitrate_mode\";s:3:\"cbr\";s:5:\"codec\";s:4:\"LAME\";s:7:\"encoder\";s:9:\"LAME3.100\";s:8:\"lossless\";b:0;s:15:\"encoder_options\";s:6:\"CBR320\";s:17:\"compression_ratio\";d:0.22675736961451248;s:10:\"fileformat\";s:3:\"mp3\";s:8:\"filesize\";i:5242880;s:9:\"mime_type\";s:10:\"audio/mpeg\";s:6:\"length\";i:131;s:16:\"length_formatted\";s:4:\"2:11\";s:5:\"title\";s:24:\"Rcnry Song — Ünïcode\";s:6:\"artist\";s:14:\"Rcnry O\'Artist\";s:5:\"album\";s:11:\"Rcnry Album\";s:4:\"year\";s:4:\"2026\";s:5:\"genre\";s:11:\"Kcnry Genre\";s:4:\"band\";s:10:\"Rcnry Band\";s:8:\"composer\";s:14:\"Rcnry Composer\";s:7:\"comment\";s:29:\"Rcnry \"comment\" line\nline two\";s:6:\"lyrics\";s:23:\"Rcnry lyrics; a } brace\";s:9:\"publisher\";s:15:\"Rcnry Publisher\";s:9:\"copyright\";s:18:\"© Rcnry Copyright\";s:10:\"encoded_by\";s:13:\"Rcnry Encoder\";s:12:\"track_number\";s:1:\"1\";}'),(60,1,'acme_contact','Phone (201) 555-0123, token @@token-github@@');
/*!40000 ALTER TABLE `wp_postmeta` ENABLE KEYS */;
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

--
-- Dumping data for table `wp_posts`
--

LOCK TABLES `wp_posts` WRITE;
/*!40000 ALTER TABLE `wp_posts` DISABLE KEYS */;
INSERT INTO `wp_posts` VALUES (1,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','Kcnry post content <!-- wp:paragraph --><p>kcnry</p><!-- /wp:paragraph -->','Kcnry post title','Kcnry excerpt','publish','open','open','','kcnry-post-1','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=1',0,'post','',0),(2,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','Kcnry page content <!-- wp:paragraph --><p>kcnry</p><!-- /wp:paragraph -->','Kcnry page title','','publish','open','open','','kcnry-page-2','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=2',0,'page','',0),(4,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','Kcnry post content <!-- wp:paragraph --><p>kcnry</p><!-- /wp:paragraph -->','Kcnry protected','','publish','open','open','rcnry-post-secret','kcnry-post-4','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=4',0,'post','',0),(5,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','Kcnry attachment content <!-- wp:paragraph --><p>kcnry</p><!-- /wp:paragraph -->','Kcnry attachment title','','publish','open','open','','kcnry-attachment-5','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=5',0,'attachment','image/jpeg',0),(6,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','Kcnry attachment content <!-- wp:paragraph --><p>kcnry</p><!-- /wp:paragraph -->','Kcnry attachment title','','publish','open','open','','kcnry-attachment-6','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=6',0,'attachment','image/jpeg',0),(10,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','{\"rcnry_field\":\"rcnry value\"}','rcnry.admin@mail.test','','request-pending','open','open','$P$Brcnry.confirm.key','export_personal_data','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=10',0,'user_request','',0),(11,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','Kcnry nav_menu_item content <!-- wp:paragraph --><p>kcnry</p><!-- /wp:paragraph -->','Kcnry nav_menu_item title','','publish','open','open','','kcnry-nav-menu-item-11','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=11',0,'nav_menu_item','',0),(12,0,'2026-11-01 09:00:00','2026-11-01 09:00:00','[]','rcnry.requester@mail.test','','request-confirmed','open','open','','remove_personal_data','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=12',0,'user_request','',0),(20,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','Kcnry revision content <!-- wp:paragraph --><p>kcnry</p><!-- /wp:paragraph -->','Kcnry revision title','','publish','open','open','','kcnry-revision-20','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=20',0,'revision','',0),(21,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','Kcnry custom_css content <!-- wp:paragraph --><p>kcnry</p><!-- /wp:paragraph -->','Kcnry custom_css title','','publish','open','open','','kcnry-custom-css-21','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=21',0,'custom_css','',0),(22,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','Kcnry customize_changeset content <!-- wp:paragraph --><p>kcnry</p><!-- /wp:paragraph -->','Kcnry customize_changeset title','','publish','open','open','','kcnry-customize-changeset-22','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=22',0,'customize_changeset','',0),(23,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','Kcnry oembed_cache content <!-- wp:paragraph --><p>kcnry</p><!-- /wp:paragraph -->','Kcnry oembed_cache title','','publish','open','open','','kcnry-oembed-cache-23','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=23',0,'oembed_cache','',0),(24,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','Kcnry wp_block content <!-- wp:paragraph --><p>kcnry</p><!-- /wp:paragraph -->','Kcnry wp_block title','','publish','open','open','','kcnry-wp-block-24','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=24',0,'wp_block','',0),(25,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','Kcnry wp_template content <!-- wp:paragraph --><p>kcnry</p><!-- /wp:paragraph -->','Kcnry wp_template title','','publish','open','open','','kcnry-wp-template-25','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=25',0,'wp_template','',0),(26,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','Kcnry wp_template_part content <!-- wp:paragraph --><p>kcnry</p><!-- /wp:paragraph -->','Kcnry wp_template_part title','','publish','open','open','','kcnry-wp-template-part-26','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=26',0,'wp_template_part','',0),(27,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','Kcnry wp_global_styles content <!-- wp:paragraph --><p>kcnry</p><!-- /wp:paragraph -->','Kcnry wp_global_styles title','','publish','open','open','','kcnry-wp-global-styles-27','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=27',0,'wp_global_styles','',0),(28,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','Kcnry wp_navigation content <!-- wp:paragraph --><p>kcnry</p><!-- /wp:paragraph -->','Kcnry wp_navigation title','','publish','open','open','','kcnry-wp-navigation-28','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=28',0,'wp_navigation','',0),(29,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','Kcnry wp_font_family content <!-- wp:paragraph --><p>kcnry</p><!-- /wp:paragraph -->','Kcnry wp_font_family title','','publish','open','open','','kcnry-wp-font-family-29','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=29',0,'wp_font_family','',0),(30,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','Kcnry wp_font_face content <!-- wp:paragraph --><p>kcnry</p><!-- /wp:paragraph -->','Kcnry wp_font_face title','','publish','open','open','','kcnry-wp-font-face-30','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=30',0,'wp_font_face','',0),(31,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','','Kcnry song title','','inherit','open','closed','','kcnry-song','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',1,'https://kcnry-site.test/wp-content/uploads/2026/11/kcnry-song.mp3',0,'attachment','audio/mpeg',0),(40,1,'2026-11-01 09:00:00','2026-11-01 09:00:00','Kcnry draft <!-- wp:paragraph --><p>Mail scnry.author@scnry-mail.it or call 312 345 6789; IP 93.184.216.34; key @@token-aws@@.</p><!-- /wp:paragraph -->','Kcnry meet scnry.title@scnry-mail.it','Kcnry call +1 201-555-0123','draft','open','open','','kcnry-draft-40','','','2026-11-01 09:00:00','2026-11-01 09:00:00','',0,'https://kcnry-site.test/?p=40',0,'post','',0);
/*!40000 ALTER TABLE `wp_posts` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_term_relationships`
--

DROP TABLE IF EXISTS `wp_term_relationships`;
CREATE TABLE `wp_term_relationships` (
  `object_id` bigint unsigned NOT NULL DEFAULT '0',
  `term_taxonomy_id` bigint unsigned NOT NULL DEFAULT '0',
  `term_order` int NOT NULL DEFAULT '0',
  PRIMARY KEY (`object_id`,`term_taxonomy_id`),
  KEY `term_taxonomy_id` (`term_taxonomy_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `wp_term_relationships`
--

LOCK TABLES `wp_term_relationships` WRITE;
/*!40000 ALTER TABLE `wp_term_relationships` DISABLE KEYS */;
INSERT INTO `wp_term_relationships` VALUES (1,1,0),(1,2,0);
/*!40000 ALTER TABLE `wp_term_relationships` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `wp_term_taxonomy`
--

DROP TABLE IF EXISTS `wp_term_taxonomy`;
CREATE TABLE `wp_term_taxonomy` (
  `term_taxonomy_id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `term_id` bigint unsigned NOT NULL DEFAULT '0',
  `taxonomy` varchar(32) NOT NULL DEFAULT '',
  `description` longtext NOT NULL,
  `parent` bigint unsigned NOT NULL DEFAULT '0',
  `count` bigint NOT NULL DEFAULT '0',
  PRIMARY KEY (`term_taxonomy_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `wp_term_taxonomy`
--

LOCK TABLES `wp_term_taxonomy` WRITE;
/*!40000 ALTER TABLE `wp_term_taxonomy` DISABLE KEYS */;
INSERT INTO `wp_term_taxonomy` VALUES (1,1,'category','Kcnry category description',0,1),(2,2,'post_tag','',0,1);
/*!40000 ALTER TABLE `wp_term_taxonomy` ENABLE KEYS */;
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

--
-- Dumping data for table `wp_termmeta`
--

LOCK TABLES `wp_termmeta` WRITE;
/*!40000 ALTER TABLE `wp_termmeta` DISABLE KEYS */;
INSERT INTO `wp_termmeta` VALUES (1,1,'acme_term_color','xcnry-red'),(2,2,'acme_term_owner','xcnry.owner@mail.test'),(3,1,'acme_term_contact','scnry.term@scnry-mail.it');
/*!40000 ALTER TABLE `wp_termmeta` ENABLE KEYS */;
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
  PRIMARY KEY (`term_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `wp_terms`
--

LOCK TABLES `wp_terms` WRITE;
/*!40000 ALTER TABLE `wp_terms` DISABLE KEYS */;
INSERT INTO `wp_terms` VALUES (1,'Kcnry Uncategorized','kcnry-uncategorized',0),(2,'Kcnry Tag','kcnry-tag',0);
/*!40000 ALTER TABLE `wp_terms` ENABLE KEYS */;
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

--
-- Dumping data for table `wp_usermeta`
--

LOCK TABLES `wp_usermeta` WRITE;
/*!40000 ALTER TABLE `wp_usermeta` DISABLE KEYS */;
INSERT INTO `wp_usermeta` VALUES (101,1,'session_tokens','a:1:{s:9:\"xcnryhash\";a:4:{s:10:\"expiration\";i:1700000000;s:2:\"ip\";s:8:\"10.0.0.1\";s:2:\"ua\";s:8:\"xcnry-ua\";s:5:\"login\";i:1699990000;}}'),(102,1,'nickname','rcnry_admin'),(103,1,'first_name','Rcnry-Ada'),(104,1,'last_name','Rcnry-Lovelace'),(105,1,'description','Rcnry biography: I live in Rcnry Town.'),(106,1,'rich_editing','true'),(107,1,'syntax_highlighting','true'),(108,1,'comment_shortcuts','false'),(109,1,'admin_color','fresh'),(110,1,'use_ssl','0'),(111,1,'show_admin_bar_front','true'),(112,1,'locale',''),(113,1,'wp_capabilities','a:1:{s:13:\"administrator\";b:1;}'),(114,1,'wp_user_level','10'),(115,1,'dismissed_wp_pointers','kcnry_pointer'),(116,1,'show_welcome_panel','1'),(117,1,'default_password_nag',''),(118,1,'enable_custom_fields','1'),(119,1,'infinite_scrolling',''),(120,1,'wp_dashboard_quick_press_last_post_id','4'),(121,1,'wp_user-settings','libraryContent=browse&kcnry=1'),(122,1,'wp_user-settings-time','1700000000'),(123,1,'wp_media_library_mode','grid'),(124,1,'wp_persisted_preferences','a:2:{s:4:\"core\";a:1:{s:26:\"isComplementaryAreaVisible\";b:1;}s:9:\"_modified\";s:24:\"2026-11-01T10:00:00.000Z\";}'),(125,1,'nav_menu_recently_edited','11'),(126,1,'closedpostboxes_dashboard','a:0:{}'),(127,1,'metaboxhidden_dashboard','a:1:{i:0;s:21:\"dashboard_quick_press\";}'),(128,1,'managenav-menuscolumnshidden','a:2:{i:0;s:11:\"link-target\";i:1;s:3:\"xfn\";}'),(129,1,'meta-box-order_dashboard','a:1:{s:6:\"normal\";s:19:\"dashboard_right_now\";}'),(130,1,'screen_layout_post','2'),(131,1,'edit_post_per_page','20'),(132,1,'edit_page_per_page','20'),(133,1,'edit_category_per_page','20'),(134,1,'users_per_page','20'),(135,1,'edit_comments_per_page','20'),(136,1,'upload_per_page','40'),(137,1,'plugins_per_page','999'),(138,1,'export_personal_data_requests_per_page','20'),(139,1,'remove_personal_data_requests_per_page','20'),(140,1,'_application_passwords','a:1:{i:0;a:4:{s:4:\"uuid\";s:10:\"xcnry-uuid\";s:4:\"name\";s:9:\"xcnry app\";s:8:\"password\";s:14:\"$generic$xcnry\";s:7:\"last_ip\";s:8:\"10.0.0.2\";}}'),(141,1,'_new_email','a:2:{s:4:\"hash\";s:10:\"xcnry-hash\";s:8:\"newemail\";s:19:\"xcnry.new@mail.test\";}'),(142,1,'community-events-location','a:5:{s:11:\"description\";s:10:\"Xcnry City\";s:8:\"latitude\";s:4:\"45.0\";s:9:\"longitude\";s:3:\"9.0\";s:7:\"country\";s:2:\"IT\";s:2:\"ip\";s:8:\"10.0.0.3\";}'),(143,1,'acme_last_login','xcnry 2026-11-01'),(144,2,'nickname','rcnry editor nick'),(145,2,'first_name','Rcnry Twin'),(146,2,'last_name','Rcnry-Smith'),(147,2,'description',''),(148,2,'wp_capabilities','a:1:{s:6:\"editor\";b:1;}'),(149,2,'wp_user_level','7'),(150,3,'nickname','rcnry_author'),(151,3,'first_name',''),(152,3,'last_name',NULL),(153,3,'wp_capabilities','a:1:{s:6:\"author\";b:1;}'),(154,9,'nickname','rcnry_orphan'),(155,9,'first_name','Rcnry Twin'),(156,9,'last_name','Rcnry-Orphan'),(157,9,'acme_profile','a:1:{s:5:\"phone\";s:7:\"5550100\";}'),(158,1,'wporg_favorites','rcnry_wporg_user'),(159,1,'acme_billing_phone','5550100'),(160,2,'acme_notes','Reach me at scnry.editor@scnry-mail.it or 2a00:1450:4001:82a::200e'),(161,3,'acme_double','s:52:\"a:1:{s:5:\"reply\";s:26:\"scnry.double@scnry-mail.it\";}\";');
/*!40000 ALTER TABLE `wp_usermeta` ENABLE KEYS */;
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
  `acme_note` varchar(255) DEFAULT NULL,
  PRIMARY KEY (`ID`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `wp_users`
--

LOCK TABLES `wp_users` WRITE;
/*!40000 ALTER TABLE `wp_users` DISABLE KEYS */;
INSERT INTO `wp_users` VALUES (1,'rcnry_admin','$P$Brcnry-admin-nice.pass','rcnry-admin-nice','rcnry.admin@mail.test','https://rcnry-admin-nice.test','2020-01-02 03:04:05','',0,'Rcnry Admin Display','Admin cell +39 312 345 6789'),(2,'rcnry_editor','$P$Brcnry-editor-nice.pass','rcnry-editor-nice','rcnry.editor@mail.test','https://rcnry-editor-nice.test','2020-01-02 03:04:05','1700000000:$P$Brcnry.key',0,'Rcnry Editor Display','Kcnry editor note'),(3,'rcnry_author','$P$Brcnry-author-nice.pass','rcnry-author-nice','rcnry.author@mail.test','','2020-01-02 03:04:05','',0,'Rcnry Author Display','Kcnry nothing to find');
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

-- Dump completed on 2026-11-30 10:00:00
