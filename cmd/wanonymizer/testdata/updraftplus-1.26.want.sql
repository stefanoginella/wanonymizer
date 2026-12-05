# WordPress MySQL database backup
# Created by UpdraftPlus version 1.26.16 (https://updraftplus.com)
# WordPress Version: 6.9, running on PHP 8.3.14 (Apache/2.4.62), MySQL 8.4.3
# Backup of: https://example.org
# Home URL: https://example.org
# Content URL: https://example.org/wp-content
# Uploads URL: https://example.org/wp-content/uploads
# Table prefix: wp_
# Filtered table prefix: wp_
# ABSPATH: /var/www/html/
# Site info: multisite=0
# Site info: sql_mode=NO_ZERO_IN_DATE,NO_ZERO_DATE
# Site info: end
# Skipped tables: none
# Generated: Friday 27. November 2026 10:00 UTC
# Hostname: localhost
# Database: `wordpress`
# --------------------------------------------------------

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!40101 SET NAMES utf8mb4 */;
/*!40101 SET foreign_key_checks = 0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;


# Table: `wp_users`
# Approximate rows expected in table: 3

# Delete any existing table `wp_users`

DROP TABLE IF EXISTS `wp_users`;


# Table structure of table `wp_users`

CREATE TABLE `wp_users` (
  `ID` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `user_login` varchar(60) COLLATE utf8mb4_unicode_520_ci NOT NULL DEFAULT '',
  `user_pass` varchar(255) COLLATE utf8mb4_unicode_520_ci NOT NULL DEFAULT '',
  `user_nicename` varchar(50) COLLATE utf8mb4_unicode_520_ci NOT NULL DEFAULT '',
  `user_email` varchar(100) COLLATE utf8mb4_unicode_520_ci NOT NULL DEFAULT '',
  `user_url` varchar(100) COLLATE utf8mb4_unicode_520_ci NOT NULL DEFAULT '',
  `user_registered` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `user_activation_key` varchar(255) COLLATE utf8mb4_unicode_520_ci NOT NULL DEFAULT '',
  `user_status` int(11) NOT NULL DEFAULT 0,
  `display_name` varchar(250) COLLATE utf8mb4_unicode_520_ci NOT NULL DEFAULT '',
  `acme_avatar` blob DEFAULT NULL,
  PRIMARY KEY (`ID`),
  KEY `user_login_key` (`user_login`),
  KEY `user_nicename` (`user_nicename`),
  KEY `user_email` (`user_email`)
) ENGINE=InnoDB AUTO_INCREMENT=7704 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci ;

#
# Data contents of table `wp_users`
#

INSERT INTO `wp_users` VALUES (7701, {{login rcnry_quin 60}}, {{pass 255}}, {{slug rcnry_quin 50}}, {{email rcnry.quin@mail.test 100 rcnry_quin}}, {{url 100}}, '2012-09-10 11:12:13', '', 0, {{name rcnry_quin 250}}, 0x6b636e72790a),
 (7702, {{login rcnry_rio 60}}, {{pass 255}}, {{slug rcnry_rio 50}}, {{email rcnry.rio@mail.test 100 rcnry_rio}}, {{url 100}}, '2012-09-11 11:12:13', '', 0, {{name rcnry_rio 250}}, NULL),
 (7703, {{login rcnry_sam 60}}, {{pass 255}}, {{slug rcnry_sam 50}}, {{email rcnry.sam@mail.test 100 rcnry_sam}}, '', '2012-09-12 11:12:13', '', 0, {{name rcnry_sam 250}}, '');

#
# End of data contents of table `wp_users`
# --------------------------------------------------------



# Table: `wp_acme_stats`
# Approximate rows expected in table: 2

# Delete any existing table `wp_acme_stats`

DROP TABLE IF EXISTS `wp_acme_stats`;


# Table structure of table `wp_acme_stats`

CREATE TABLE `wp_acme_stats` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `ip` varchar(45) NOT NULL DEFAULT '',
  `hits` int(11) NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci ;

#
# Data contents of table `wp_acme_stats`
#

INSERT INTO `wp_acme_stats` VALUES (1, {{ip4 s1 45}}, 12),
 (2, {{ip4 s2 45}}, 3);

#
# End of data contents of table `wp_acme_stats`
# --------------------------------------------------------



# Table: `old_users`
# Approximate rows expected in table: 2

# Delete any existing table `old_users`

DROP TABLE IF EXISTS `old_users`;


# Table structure of table `old_users`

CREATE TABLE `old_users` (
  `ID` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `user_login` varchar(60) COLLATE utf8mb4_unicode_520_ci NOT NULL DEFAULT '',
  `user_pass` varchar(255) COLLATE utf8mb4_unicode_520_ci NOT NULL DEFAULT '',
  `user_nicename` varchar(50) COLLATE utf8mb4_unicode_520_ci NOT NULL DEFAULT '',
  `user_email` varchar(100) COLLATE utf8mb4_unicode_520_ci NOT NULL DEFAULT '',
  `user_url` varchar(100) COLLATE utf8mb4_unicode_520_ci NOT NULL DEFAULT '',
  `user_registered` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `user_activation_key` varchar(255) COLLATE utf8mb4_unicode_520_ci NOT NULL DEFAULT '',
  `user_status` int(11) NOT NULL DEFAULT 0,
  `display_name` varchar(250) COLLATE utf8mb4_unicode_520_ci NOT NULL DEFAULT '',
  PRIMARY KEY (`ID`),
  KEY `user_login_key` (`user_login`),
  KEY `user_nicename` (`user_nicename`),
  KEY `user_email` (`user_email`)
) ENGINE=InnoDB AUTO_INCREMENT=9403 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci ;

#
# Data contents of table `old_users`
#

INSERT INTO `old_users` VALUES (9401, {{login rcnry_tao 60}}, {{pass 255}}, {{slug rcnry_tao 50}}, {{email rcnry.tao@mail.test 100 rcnry_tao}}, {{url 100}}, '2011-10-11 12:13:14', '', 0, {{name rcnry_tao 250}}),
 (9402, {{login rcnry_uma 60}}, {{pass 255}}, {{slug rcnry_uma 50}}, {{email rcnry.uma@mail.test 100 rcnry_uma}}, {{url 100}}, '2011-10-12 12:13:14', '', 0, {{name rcnry_uma 250}});

#
# End of data contents of table `old_users`
# --------------------------------------------------------

/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
