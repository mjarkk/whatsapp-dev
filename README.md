# WhatsApp-Dev

![Screenshot](/screenshot.jpeg?raw=true "Screenshot")

Maildev, but for the WhatsApp business API.

This API is mainly designed for 2 things:

1. Locally test WhatsApp API code without all the hassle of the WhatsApp's testing phone number (handy if you work with multiple people)
2. Staging / Testing environment where you can freely test your WhatsApp integration code and don't have to be afraid of accidentally sending messages to real people or be limited to the testing API and have to change your api key every single day.

## Local setup and run

```
go run . --webhook-url http://your-app-webhook.local:8080/webhook
```

Replace `https://graph.facebook.com` with an instance of WhatsApp-Dev `http://localhost:1090` and, assuming you have setup your instance of WhatsApp-Dev the same as the real api, this should be 👌.

## Docker setup and run

```sh
# IMPORTANT! If you don't do this, docker will create a folder instead of a file
touch db.sqlite

docker run \
  -it \
  --rm \
  -p 1090:1090 \
  -v `pwd`/db.sqlite:/usr/src/app/db.sqlite \
  ghcr.io/mjarkk/whatsapp-dev:latest \
  app --webhook-url http://your-app-webhook.local:8080/api/webhook
```

Replace `https://graph.facebook.com` with an instance of WhatsApp-Dev `http://localhost:1090` and, assuming you have setup your instance of WhatsApp-Dev the same as the real api, this should be 👌.

Now visit http://localhost:1090 to see whatsapp-dev

## Options:

| name                          | flag                             | env                            | default                           |
| ----------------------------- | -------------------------------- | ------------------------------ | --------------------------------- |
| webhook url (required)        | `--webhook-url` `-w`             | `WEBHOOK_URL`                  |                                   |
| webhook verify token          | `--webhook-verify-token` `-t`    | `WEBHOOK_VERIFY_TOKEN`         | _Randomly generated_              |
| Secrets seed                  | `--secrets-seed` `-s`            | `SECRETS_SEED`                 | `fallback-secrets-seed`           |
| HTTP address                  | `--http-addr` `-a`               | `HTTP_ADDR`                    | `:1090`                           |
| HTTP server username          | `--http-username` `-u`           | `HTTP_USERNAME`                | _No auth required if not defined_ |
| HTTP server password          | `--http-password` `-p`           | `HTTP_PASSWORD`                | _No auth required if not defined_ |
| Mocked phone number           | `--whatsapp-phone-number`        | `WHATSAPP_PHONE_NUMBER`        | _Randomly generated_              |
| Mocked phone number id        | `--whatsapp-phone-number-id`     | `WHATSAPP_PHONE_NUMBER_ID`     | _Randomly generated_              |
| Mocked WhatsApp Business Account id | `--whatsapp-business-account-id` | `WHATSAPP_BUSINESS_ACCOUNT_ID` | _Randomly generated_        |
| Mocked business display name  | `--whatsapp-display-name`        | `WHATSAPP_DISPLAY_NAME`        | `WhatsApp Dev`                    |
| Facebook Graph token          | `--facebook-graph-token`         | `FACEBOOK_GRAPH_TOKEN`         | _Randomly generated_              |
| Facebook developer app id     | `--facebook-app-id`              | `FACEBOOK_APP_ID`              | _Randomly generated_              |
| Facebook developer app secret | `--facebook-app-secret`          | `FACEBOOK_APP_SECRET`          | _Randomly generated_              |

_Note that all randomly generated values are generated using the secrets seed. If you don't change your seed, all randomly generated values will stay the same when restarting the service_

The app id, WABA id and business portfolio id are shown in the header of the web UI and returned by `GET /api/info`.

## Mocked Graph API

All Graph routes accept any version above `v10` (`/v21.0/...`, `/v24.0/...`). They take the token as `Authorization: Bearer <token>` or as `?access_token=`. Valid tokens are the static Graph token from the options above and the business tokens handed out by Embedded Signup. Errors use Meta's error envelope (`{"error":{"message","type":"OAuthException","code","error_subcode","error_data","fbtrace_id"}}`).

| Method | Path | What it does |
| ------ | ---- | ------------ |
| `GET` | `/sdk.js`, `/{locale}/sdk.js` | Fake Facebook JS SDK: `FB.init`, `FB.login`, `FB.getLoginStatus` |
| `GET` | `/{version}/dialog/oauth` | The Embedded Signup dialog: the popup `FB.login` opens, or the page an app redirects to with `redirect_uri` |
| `GET` | `/{version}/oauth/access_token` | Exchanges the signup code for a business token (`client_id`, `client_secret`, `code`, and `redirect_uri` for redirect codes) |
| `GET` | `/{version}/debug_token` | Inspects a token (`input_token`); `granular_scopes` holds the shared WABA id. Needs the app access token `{app-id}\|{app-secret}` or the static Graph token |
| `POST` | `/{version}/{phone-number-id}/messages` | Send `text`, `template`, `image` and `document` messages |
| `POST` | `/{version}/{phone-number-id}/media` | Upload media (multipart `file`, `type`, `messaging_product`) |
| `POST` | `/{version}/{phone-number-id}/smb_app_data` | Start the coexistence contacts (`smb_app_state_sync`) or history sync |
| `GET` | `/{version}/{phone-number-id}` | Phone number node (`fields=` supported, e.g. `is_on_biz_app,platform_type,status`) |
| `GET` | `/{version}/{waba-id}` | WhatsApp Business Account node |
| `GET` | `/{version}/{media-id}` | Media node with a download `url` that is valid for 5 minutes |
| `GET` | `/whatsapp_business/attachments/?mid=...` | Media download, needs the bearer token |
| `GET` | `/{version}/{waba-id}/phone_numbers` | Lists the one mocked phone number |
| `GET` `POST` `DELETE` | `/{version}/{waba-id}/subscribed_apps` | Webhook subscription of the app |
| `GET` `POST` `DELETE` | `/{version}/{waba-id}/message_templates` | List, create (starts `PENDING`) and delete templates |

Webhooks are signed with the app secret (`X-Hub-Signature-256`) and keep the existing random forced retries. The fields sent are `messages` (customer messages, media and statuses), `smb_message_echoes`, `smb_app_state_sync`, `history`, `account_update` and `message_template_status_update`. The payload shapes follow Meta's [webhook reference](https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/reference/).

Notable behaviour:

- Every outgoing message gets `sent`, `delivered` and `read` statuses two seconds apart. `sent` carries `pricing`; the `conversation` object is left out, as Meta does from v24.
- Free-form messages fail asynchronously with a `failed` status and error `131047` more than 24 hours after the customer's last message. Once the number onboarded, only customer messages since the last onboarding count, as with [coexistence](https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/onboarding-business-app-users); a number that never onboarded is a plain Cloud API number, where every customer message counts. Templates still go through.
- Sending a template that is not `APPROVED` (or does not exist in that language) answers HTTP 404 with error `132001`. A header or body text parameter with a newline, a tab or more than four spaces in a row answers HTTP 400 with error `132018`. Templates created in the UI are approved straight away; templates created through Graph start `PENDING`.
- Contacts carry a profile name, `wa_id` and a business-scoped user id (`user_id`, e.g. `NL.1234...`). Phone numbers may be written as `+31 6 12345678`.

## Embedded Signup and coexistence

Open http://localhost:1090/embedded-signup.html for a small integrator page that runs the whole flow against whatsapp-dev. An app does the same:

1. Load `http://localhost:1090/sdk.js` instead of `https://connect.facebook.net/en_US/sdk.js` and call `FB.init({ appId: <whatsapp-dev app id>, version: 'v21.0' })`.
2. Listen for `message` events from whatsapp-dev's origin. They carry `{"type":"WA_EMBEDDED_SIGNUP","event":"FINISH_WHATSAPP_BUSINESS_APP_ONBOARDING","data":{"phone_number_id","waba_id","business_id"}}` (or `CANCEL`, `ERROR`).
3. Call `FB.login(callback, { config_id, response_type: 'code', override_default_response_type: true, extras: { featureType: 'whatsapp_business_app_onboarding', sessionInfoVersion: '3' } })`. With `extras.version: 'v5'` the popup sends the [v5 payload](https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/version-5), where coexistence is on unless `features` opts out. Without `featureType` you get the plain flow and a `FINISH` event.
4. In the popup, click **Continue**, keep or untick **Share chat history**, click **I confirmed in the WhatsApp Business app** and **Finish**. **Cancel** and **Simulate error** send `CANCEL` and `ERROR` instead.
5. Exchange the code on your server: `GET /v21.0/oauth/access_token?client_id=...&client_secret=...&code=...` → `{"access_token":"EAA...","token_type":"bearer"}`. Codes are single use and expire after 5 minutes.
6. `POST /v21.0/{waba-id}/subscribed_apps` with the business token.
7. Within 24 hours, `POST /v21.0/{phone-number-id}/smb_app_data` with `{"messaging_product":"whatsapp","sync_type":"smb_app_state_sync"}` and then `"sync_type":"history"`. Each sync can run once per onboarding. The webhooks arrive shortly after: contacts, then history in three phases with media follow-ups, or error `2593109` when the business declined to share history.

### Without the JS SDK (redirect)

An app can also send the browser to the dialog itself, as in Meta's [manual login flow](https://developers.facebook.com/docs/facebook-login/guides/advanced/manual-flow):

1. Redirect to `http://localhost:1090/v24.0/dialog/oauth?client_id=...&config_id=...&redirect_uri=...&state=...&response_type=code&override_default_response_type=true&extras={"setup":{},"featureType":"whatsapp_business_app_onboarding","sessionInfoVersion":"3"}`.
2. **Finish** sends the browser to `redirect_uri?code=...&state=...`. **Cancel** sends it to `redirect_uri?error=access_denied&error_code=200&error_description=Permissions+error.&error_reason=user_denied&state=...`. There is no **Simulate error**, because without an opener the dialog has nobody to post `ERROR` to.
3. Exchange the code with the identical `redirect_uri`. A different or missing one fails with error 100, subcode 36008. Codes from the popup fail the same way when the exchange passes a `redirect_uri`.
4. Find the shared WABA with `GET /v24.0/debug_token?input_token=<business token>&access_token=<app id>|<app secret>`: `data.granular_scopes[].target_ids`. A revoked or unknown token answers `is_valid: false` with the error inside `data`.

`PARTNER_ADDED` (`account_update`) is sent when the signup completes, together with `ACCOUNT_RECONNECTED` when the number was offboarded with `ACCOUNT_OFFBOARDED`. Coexistence is described in [Onboarding WhatsApp Business app users](https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/onboarding-business-app-users).

## Simulating things in the web UI

- **Account page**: disconnect the account with a reason (sends `account_update` `PARTNER_REMOVED`, revokes the business tokens (error `190`) and makes sends with the static token fail with `133010`), or as the business moving the WhatsApp Business app to a new phone (sends `account_update` `ACCOUNT_OFFBOARDED` with only the event; tokens stay valid but sends fail with `133010`), reconnect, and the **Meta unreachable** switch (Graph answers HTTP 503 with error code 2 and webhooks are held until you switch it off, then delivered in order).
- **Message templates**: Approve or Reject a pending template (sends `message_template_status_update`).
- **Conversations**: start one with **+** (a random customer you can edit before it is created), delete one from its **Simulate** menu, write as the customer or as the business from the WhatsApp Business app (sends `smb_message_echoes`), send images and documents with 📎, edit the profile name, **Last message 25h ago** to close the customer service window, and **Fail outgoing (131026)** to make every message to that customer fail.
- **Reset everything** (Account page): deletes all conversations, templates, media and the webhook log and undoes the Embedded Signup onboarding. The `hello_world` template is created again; identifiers and secrets stay.

## Testing without the UI: the curl API

Everything the web UI simulates can also be done with short curl commands under `/cli`, so you, a script or a coding agent like Claude can test an app without clicking through the UI. Bodies are raw text, so you never set a content type or write JSON, and the answers are plain text.

```sh
curl localhost:1090/cli/info                                        # the token, ids and webhook settings the app needs
curl -d 'Hi, is my order ready?' 'localhost:1090/cli/31612345678?wait=10'   # the customer writes and waits for the app's reply
curl -d 'Track order' localhost:1090/cli/31612345678/tap            # the customer taps a quick reply button
curl localhost:1090/cli/31612345678                                 # the whole conversation
curl localhost:1090/cli/webhooks                                    # what the app received and how it answered
```

The full reference is Markdown at http://localhost:1090/docs, written so you can hand it to an agent as is. For Claude Code, add something like this to the app's `CLAUDE.md`:

```md
whatsapp-dev runs at http://localhost:1090. To test WhatsApp flows, read http://localhost:1090/docs and use its curl API.
```

## Switching an app to the real Meta API

Change only these:

- The Graph base URL: `http://localhost:1090` → `https://graph.facebook.com`.
- The SDK URL: `http://localhost:1090/sdk.js` → `https://connect.facebook.net/en_US/sdk.js`, or for the redirect form the dialog URL: `http://localhost:1090/v24.0/dialog/oauth` → `https://www.facebook.com/v24.0/dialog/oauth`.
- The origin you accept `WA_EMBEDDED_SIGNUP` messages from: whatsapp-dev's origin → one ending in `facebook.com`. Keep this configurable next to the SDK URL.
- The app id, app secret, Embedded Signup `config_id` and webhook verify token: use the values of your Meta app. For the redirect form, also list the `redirect_uri` under Valid OAuth Redirect URIs in the Meta app; whatsapp-dev accepts any http(s) URL.

Everything else (request bodies, responses, webhooks, error codes) should behave the same. Meta's own setup is outlined below.

## Limitations / TODO

- Only text, template, image and document messages can be sent; audio, video, stickers, location, contacts and interactive messages are not mocked
- One phone number per WhatsApp Business Account
- Templates
  - Support Website, Phone number and Promo offer action buttons (currently only quick reply is supported)
  - Support Media header (currently only text is supported)

## From WhatsApp business API to this?

Replace `https://graph.facebook.com` with an instance of WhatsApp-Dev and, assuming you have setup your instance of WhatsApp-Dev the same as the real api, this should be 👌.

Note that if your instance of WhatsApp-Dev has different credentials then the real API you also need to change those.

It's recommended to use different credentials for this and the real api.

## Going from this to the real api?

Here is a rough outline of what you need todo:

- On [developers.facebook.com](https://developers.facebook.com) create a new app
  - App kind: **Other**
  - App type: **Company**
- Add WhatsApp as product
- You will probably hit a roadblock here and need to verify your Facebook business
- Add a (real) phone number under WhatsApp > Api Setup
- Setup a webhook under WhatsApp > Configuration
  - Note: the webhook url must point to a working service
- Toggle the live mode within your API
- Add a credit card to your Facebook business here: [business.facebook.com](https://business.facebook.com/billing_hub/accounts/details)
  - Note: the selected org MUST the same as the org used to created your Facebook app earlier
  - Also add your credit card under Accounts > WhatsApp business accounts

Now you _should_ be able to send the _hello_world_ template using your real phone number (note that this cost money 💸)

You can add new templates on this website [business.facebook.com](https://business.facebook.com/wa/manage/home/)
