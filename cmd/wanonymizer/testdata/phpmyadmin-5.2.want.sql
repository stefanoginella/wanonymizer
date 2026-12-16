-- phpMyAdmin SQL Dump
-- version 5.2.3
-- https://www.phpmyadmin.net/
--
-- Host: localhost
-- Generation Time: Nov 27, 2026 at 10:00 AM
-- Server version: 8.4.3
-- PHP Version: 8.3.14

SET SQL_MODE = "NO_AUTO_VALUE_ON_ZERO";
START TRANSACTION;
SET time_zone = "+00:00";


/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!40101 SET NAMES utf8mb4 */;

--
-- Database: `wordpress`
--

-- --------------------------------------------------------

--
-- Table structure for table `site2_users`
--

CREATE TABLE `site2_users` (
  `ID` bigint(20) UNSIGNED NOT NULL,
  `user_login` varchar(60) NOT NULL DEFAULT '',
  `user_pass` varchar(255) NOT NULL DEFAULT '',
  `user_nicename` varchar(50) NOT NULL DEFAULT '',
  `user_email` varchar(100) NOT NULL DEFAULT '',
  `user_url` varchar(100) NOT NULL DEFAULT '',
  `user_registered` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `user_activation_key` varchar(255) NOT NULL DEFAULT '',
  `user_status` int(11) NOT NULL DEFAULT 0,
  `display_name` varchar(250) NOT NULL DEFAULT ''
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `site2_users`
--

INSERT INTO `site2_users` (`ID`, `user_login`, `user_pass`, `user_nicename`, `user_email`, `user_url`, `user_registered`, `user_activation_key`, `user_status`, `display_name`) VALUES
(9201, {{login rcnry_kim 60}}, {{pass 255}}, {{slug rcnry_kim 50}}, {{email rcnry.kim@mail.test 100 rcnry_kim}}, {{url 100}}, '2015-06-07 08:09:10', '', 0, {{name rcnry_kim 250}}),
(9202, {{login rcnry_lea 60}}, {{pass 255}}, {{slug rcnry_lea 50}}, {{email rcnry.lea@mail.test 100 rcnry_lea}}, '', '2015-06-08 08:09:10', '', 0, {{name rcnry_lea 250}});

-- --------------------------------------------------------

--
-- Table structure for table `wp_acme_log`
--

CREATE TABLE `wp_acme_log` (
  `id` bigint(20) UNSIGNED NOT NULL,
  `message` text NOT NULL,
  `payload` varbinary(32) DEFAULT NULL,
  `created` datetime NOT NULL DEFAULT current_timestamp()
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `wp_acme_log`
--

INSERT INTO `wp_acme_log` (`id`, `message`, `payload`, `created`) VALUES
(1, 'xcnry login by xcnry.log.one@mail.test', 0x78636e7279, '2022-01-02 03:04:05'),
(2, 'xcnry login by xcnry.log.two@mail.test', NULL, '2022-01-03 03:04:05'),
(3, 'xcnry login by xcnry.log.three@mail.test', 0x00ff, '2022-01-04 03:04:05'),
(4, 'xcnry login by xcnry.log.four@mail.test', NULL, '2022-01-05 03:04:05');

-- --------------------------------------------------------

--
-- Table structure for table `wp_users`
--

CREATE TABLE `wp_users` (
  `ID` bigint(20) UNSIGNED NOT NULL,
  `user_login` varchar(60) NOT NULL DEFAULT '',
  `user_pass` varchar(255) NOT NULL DEFAULT '',
  `user_nicename` varchar(50) NOT NULL DEFAULT '',
  `user_email` varchar(100) NOT NULL DEFAULT '',
  `user_url` varchar(100) NOT NULL DEFAULT '',
  `user_registered` datetime NOT NULL DEFAULT '0000-00-00 00:00:00',
  `user_activation_key` varchar(255) NOT NULL DEFAULT '',
  `user_status` int(11) NOT NULL DEFAULT 0,
  `display_name` varchar(250) NOT NULL DEFAULT '',
  `acme_bits` bit(3) DEFAULT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_520_ci;

--
-- Dumping data for table `wp_users`
--

INSERT INTO `wp_users` (`ID`, `user_login`, `user_pass`, `user_nicename`, `user_email`, `user_url`, `user_registered`, `user_activation_key`, `user_status`, `display_name`, `acme_bits`) VALUES
(7501, {{login rcnry_ivy 60}}, {{pass 255}}, {{slug rcnry_ivy 50}}, {{email rcnry.ivy@mail.test 100 rcnry_ivy}}, {{url 100}}, '2016-05-06 07:08:09', '', 0, {{name rcnry_ivy 250}}, b'101'),
(7502, {{login rcnry_jon 60}}, {{pass 255}}, {{slug rcnry_jon 50}}, {{email rcnry.jon@mail.test 100 rcnry_jon}}, {{url 100}}, '2016-05-07 07:08:09', '', 0, {{name rcnry_jon 250}}, b'0'),
(7503, {{login rcnry_kay 60}}, {{pass 255}}, {{slug rcnry_kay 50}}, {{email rcnry.kay@mail.test 100 rcnry_kay}}, {{url 100}}, '2016-05-08 07:08:09', '', 0, {{name rcnry_kay 250}}, NULL);

--
-- Indexes for dumped tables
--

--
-- Indexes for table `site2_users`
--
ALTER TABLE `site2_users`
  ADD PRIMARY KEY (`ID`),
  ADD KEY `user_login_key` (`user_login`),
  ADD KEY `user_nicename` (`user_nicename`),
  ADD KEY `user_email` (`user_email`);

--
-- Indexes for table `wp_acme_log`
--
ALTER TABLE `wp_acme_log`
  ADD PRIMARY KEY (`id`);

--
-- Indexes for table `wp_users`
--
ALTER TABLE `wp_users`
  ADD PRIMARY KEY (`ID`),
  ADD KEY `user_login_key` (`user_login`),
  ADD KEY `user_nicename` (`user_nicename`),
  ADD KEY `user_email` (`user_email`);

--
-- AUTO_INCREMENT for dumped tables
--

--
-- AUTO_INCREMENT for table `site2_users`
--
ALTER TABLE `site2_users`
  MODIFY `ID` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=9203;

--
-- AUTO_INCREMENT for table `wp_acme_log`
--
ALTER TABLE `wp_acme_log`
  MODIFY `id` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=5;

--
-- AUTO_INCREMENT for table `wp_users`
--
ALTER TABLE `wp_users`
  MODIFY `ID` bigint(20) UNSIGNED NOT NULL AUTO_INCREMENT, AUTO_INCREMENT=7504;
COMMIT;

/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
