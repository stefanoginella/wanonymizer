---
id: R-013
title: woocommerce pack gaps
date: 2026-12-21
---

## Summary

Question (Q-007): which fields hold personal data, secrets, or payment values in the places of backlog rows B-022, B-023, B-030, B-031, B-032, B-035, and B-036, beyond what [R-008](R-008-woocommerce-data.md) and [R-010](R-010-woocommerce-extensions-data.md) say? Four researchers answered on 2026-12-21, from WooCommerce 11.3.1, Subscriptions 9.5.0 (GPL mirror `wp-premium/woocommerce-subscriptions`, commit b33d5c8), Stripe Gateway 11.3.0 (commit 276d514) and 8.0.0, PayPal Payments 4.2.3 and 2.9.6, and the Stripe API reference.

Answer:

- R-008 does not name the user meta `_wc_email_verification_reset_proof_<pfx>`: a serialized `{key_hash, email_hash}`, two hashes only. `last_disconnected_user_data` of `woocommerce_helper_data` is a copy of `auth_user_data`, `{name, email}`.
- In WooCommerce 11.3.1 every `WC_Email` has `cc` and `bcc` settings while the "Email improvements" feature is on. Of Subscriptions 9.5.0, 13 emails inherit them, not only the two that B-030 names.
- `woocommerce_subscriptions_failed_scheduled_actions` and `woocommerce_subscriptions_early_renewal_lock_<id>` hold IDs, a time, and a random lock ID: no person, no secret.
- R-010 is wrong on `_stripe_multibanco`: it holds `{amount, entity, reference}`. `wc_stripe_checkout_session` holds a `client_secret`. The `wc_stripe_wh_*` and `wc_stripe_*oauth_*` options and `woocommerce_stripe_<method>_settings` hold no person and no secret (as R-010 says).
- Stripe's `next_action` holds more payment values than the pack names. A pre-2015 Stripe customer has `cards` and `default_card`.
- In PayPal Payments' session value `ppcp`, a purchase unit's shipping holds a name, email, phone, and address. The checkout form can hold the whole posted form: `account_password` in plain text, the card name field, and nonces. The 2.x option `woocommerce-ppcp-settings` holds `_production` and `_sandbox` copies of the client ID, secret, merchant ID, and merchant email.

The findings below give each shape with its source.

## Findings

### WooCommerce 11.3.1

- `_wc_email_verification_reset_proof_<pfx>` (`src/Internal/CustomerEmailVerification/VerificationEventListener.php:19,96-110,120-135`): `<pfx>` is the blog's table prefix without its trailing `_` (`wp`, `wp_2`; `src/Internal/Utilities/Users.php:223-226`). The value is a serialized array of exactly `key_hash` (SHA-256 of the user's `user_activation_key`) and `email_hash` (HMAC-SHA256 of the recipient email, keyed with `wp_salt('auth')`; :147-149). There is no time and no plain value. It is deleted when the reset completes (:135).
- `auth_user_data` of `woocommerce_helper_data` is exactly `{name, email}` (`includes/admin/helper/class-wc-helper.php:3138-3145`). `disconnect()` copies it as is to `last_disconnected_user_data` (:3216-3217), or `false` when it was never set, and keeps the copy after the disconnect.
- `cc` and `bcc`: `WC_Email::$supports_cc_bcc = true` (`includes/emails/class-wc-email.php:302`). `init_form_fields()` adds both fields while the feature `email_improvements` is on (:1362-1365). The feature is not on by default (`src/Internal/Features/FeaturesController.php:513`). A stored value stays after the feature is turned off. The emails `customer_new_account`, `customer_reset_password`, and the two verify emails set it to false.

### Subscriptions 9.5.0

- With `cc` and `bcc`, by inheritance: `new_renewal_order` and `new_switch_order` (extend `WC_Email_New_Order`; `includes/core/emails/class-wcs-email-new-renewal-order.php:13`, `class-wcs-email-new-switch-order.php:13`), `payment_retry` (extends `WC_Email_Failed_Order`; `includes/payment-retry/emails/class-wcs-email-payment-retry.php:18`), `customer_processing_renewal_order`, `customer_completed_renewal_order`, `customer_completed_switch_order`, `customer_on_hold_renewal_order`, `customer_renewal_invoice`, `customer_payment_retry`, `customer_cancelled_subscription` (calls `parent::init_form_fields()`, `class-wcs-email-customer-cancelled-subscription.php:204-205`), and the gifting emails `recipient_completed_renewal_order`, `gift_recipient_processing_renewal_order`, `recipient_completed_order`.
- Without them: `cancelled_subscription`, `expired_subscription`, `suspended_subscription`, `reactivated_subscription` (own `init_form_fields()`; for example `class-wcs-email-cancelled-subscription.php:164-206`), and the five `customer_notification_*` emails (`class-wcs-email-customer-notification.php:30-70`). Not checked: whether the block email editor's REST path saves `cc` and `bcc` for them (`src/Internal/EmailEditor/EmailApiController.php:139-146` in WooCommerce).
- `woocommerce_subscriptions_failed_scheduled_actions` (`includes/core/class-wcs-failed-scheduled-action-manager.php:132-139`): an array keyed by action ID, each `{args, type}`, the args a subscription or order ID.
- `woocommerce_subscriptions_early_renewal_lock_<subscription id>` (`includes/early-renewal/class-wcs-early-renewal-modal-handler.php:25,467-468`; `src/Internal/Concurrency/Subscription_Lock.php:81-85,161-171`): the string `<unix expiry>:<uuid4>`, deleted at release.

### Stripe Gateway 11.3.0

- `wc_stripe_checkout_session` in the WooCommerce session (`includes/class-wc-stripe-checkout-session-manager.php:23,134-143,530,542`): a serialized array `{session_id (cs_), client_secret (cs_…_secret_…), revision, status, message, save_payment_method_enabled, expires_at, exclusions}`. The `client_secret` lets a client finish that Checkout Session. There is no email, name, address, or URL.
- `_stripe_multibanco` (`includes/payment-methods/class-wc-stripe-upe-payment-method-multibanco.php:182-187`): serialized `{amount (an HTML price string), entity, reference}`, copied from the intent's `next_action.multibanco_display_details`. The customer pays the order with entity, reference, and amount at an ATM or in online banking (https://docs.stripe.com/payments/multibanco/accept-a-payment.md, fetched 2026-12-21).
- `wc_stripe_wh_*` (`includes/class-wc-stripe-webhook-state.php:14-34,135-137,379-385`): `monitor_began_at`, `last_success_at`, `last_failure_at` (integers), `last_error` (a fixed code such as `signature_invalid`), and `live_pending_webhooks`, each also with `test_`.
- `wc_stripe_{test_}oauth_*` (`includes/connect/class-wc-stripe-connect.php:317-319,428-430,657-671,721-722`): `updated_at`, `failed_attempts`, `last_failed_at` (integers or ''). Also `wc_stripe_oauth_deauthorization_failed_modes` (a list of `live` and `test`) and `wc_stripe_oauth_required` (read only).
- `woocommerce_stripe_<method>_settings`: no 11.3.0 code writes it (`includes/payment-methods/class-wc-stripe-upe-payment-method.php:824-848`). The legacy gateways of 8.0.0 stored only `enabled`, `title`, `description`, and Boleto's `expiration` (`includes/admin/stripe-*-settings.php`).

### Stripe API

From https://docs.stripe.com/api/payment_intents/object.md (fetched 2026-12-21). Paths are under `next_action`. "Pays" means the value opens or pays the payment without the shop's account.

- `alipay_handle_redirect`: `url`, `native_url` (iOS), and `native_data` (Android SDK data) pay. `return_url` is the shop's URL.
- `swish_handle_redirect_or_display_qr_code`: `hosted_instructions_url`, `qr_code.data`, `qr_code.image_url_png`, and `qr_code.image_url_svg` pay. `qr_code.expires_at` is a time.
- `paynow_display_qr_code`, `promptpay_display_qr_code`, `pix_display_qr_code`: `data`, `hosted_instructions_url`, `image_url_png`, and `image_url_svg` pay. Pix's `expires_at` is a time.
- Other types with payment values: `upi_handle_redirect_or_display_qr_code` (`hosted_instructions_url`, `qr_code.image_url_png`, `qr_code.image_url_svg`); `wechat_pay_redirect_to_ios_app` (`native_url`); `wechat_pay_redirect_to_android_app` (`app_id`, `nonce_str`, `package`, `partner_id`, `prepay_id`, `sign`, `timestamp`); `konbini_display_details` (`stores.*.confirmation_number`); `multibanco_display_details` (`entity`, `reference`); `oxxo_display_details` (`number`); `display_bank_transfer_instructions` (`financial_addresses`, the bank account that receives the transfer).
- Legacy customer (https://docs.stripe.com/changelog/2013-07-05/customers-include-cards-sublist-default-card-field.md, https://docs.stripe.com/changelog/2015-02-18/customers-have-source-field-accepts-source-card.md): from API 2013-07-05 to 2015-02-18, `cards` is a list object `{object, data: [card objects], url, has_more}`, and `default_card` is a card ID string. An account pinned to an older version gets both the old and the new properties. A pre-2015 charge has `card` (an object) beside `source`.

### PayPal Payments 4.2.3 and 2.9.6

- `ppcp.order.purchase_units`: a list of `PurchaseUnit` objects (`modules/ppcp-api-client/src/Entity/Order.php:39`). `shipping` is a `Shipping` object (`PurchaseUnit.php:38`) with `name` (a string; `Shipping.php:22`), `address` (an `Address`: `country_code`, `address_line_1`, `address_line_2`, `admin_area_1`, `admin_area_2`, `postal_code`; `Address.php:22-57`), `email_address` (:34), `phone_number` (a `Phone` with `national_number`; :39), and `options` (no person; :46).
- `ppcp.checkout_form` (`modules/ppcp-session/src/SessionHandler.php:121-124,341`) comes from two paths. One is the whole posted form (`CheckoutActionHandler.js:29-31,60`; `RequestData.php:54-56,86-97`; `CreateOrderEndpoint.php:374-385`). The other is `WC_Checkout::get_posted_data()` (`CheckoutFormSaver.php:43-52`). Beyond `billing_*` and `shipping_*`, it can hold `account_username`, `account_password` (in plain text, as typed), `order_comments`, the card name `ppcp-credit-card-gateway-card-name` (`modules/ppcp-card-fields/src/CardFieldsModule.php:111`), the nonces `woocommerce-process-checkout-nonce` and `woocommerce-pay-nonce`, `_wp_http_referer`, and any field that the site's theme or plugins add.
- `ppcp.order.payment_source` is a `PaymentSource` object with a `name` and a `properties` object, the raw PayPal `payment_source` JSON (`Entity/PaymentSource.php:24-31`, `Factory/OrderFactory.php:209-229`). For a PayPal wallet it can hold a name, email, phone, and address.
- The 2.x option `woocommerce-ppcp-settings` (2.9.6 `modules/ppcp-wc-gateway/src/Settings/Fields/connection-tab-fields.php:268-385`; `LoginSellerEndpoint.php:158-162`; `SettingsListener.php:304-308,565-580`) holds `merchant_email_production`, `merchant_id_production`, `client_id_production`, and `client_secret_production`, and the same four with `_sandbox`. 4.2.3 reads only the unsuffixed fields (`modules/ppcp-settings/src/Service/Migration/SettingsMigration.php:54-69`) and leaves the others in the option.
