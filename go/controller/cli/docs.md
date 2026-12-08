# whatsapp-dev curl API

whatsapp-dev at {{base}} mocks the WhatsApp Cloud API: the Graph API, webhooks and Embedded Signup. The app under test calls it instead of Meta. This API plays everyone else: the customer on their phone, the business in the WhatsApp Business app, and Meta. It can do everything the web UI at {{base}} can.

- Bodies are raw text: `curl -d 'Hello there' URL`. You don't need a content type, JSON or quoting rules. Only files (`-F file=@photo.jpg`) and template fields are forms, as shown below.
- Responses are plain text. Errors start with `error:` and come with a 4xx status.
- `-d` makes curl send a POST. Actions without a body need `-X POST`, deletes need `-X DELETE`.
- Customers are phone numbers in international format, without spaces: `31612345678` or `+31612345678`.
- If whatsapp-dev runs with `--http-username`, add `-u <username>:<password>` to every command.

## Setup

```sh
curl {{base}}/cli/info
```

This prints what the app needs: the Graph token, phone number id, WABA id, app id and secret, and the webhook URL and verify token. It also shows the account state. The app must call {{base}} instead of `https://graph.facebook.com`. Webhooks go to the webhook URL whatsapp-dev was started with.

## A typical test

```sh
# The customer writes, and the command waits up to 10 seconds for the app's reply
curl -d 'Hi, is my order ready?' '{{base}}/cli/31612345678?wait=10'
# The customer taps a quick reply button the app sent
curl -d 'Track order' '{{base}}/cli/31612345678/tap?wait=10'
# The whole conversation
curl {{base}}/cli/31612345678
# Did the app accept the webhooks?
curl {{base}}/cli/webhooks
```

## Conversations

```sh
curl {{base}}/cli/conversations                                 # all conversations, one line each
curl {{base}}/cli/31612345678                                   # one conversation with all its messages
curl -d 'Hello' {{base}}/cli/31612345678                        # the customer sends a text (starts the conversation if needed)
curl -F file=@photo.jpg -F caption=Look {{base}}/cli/31612345678   # the customer sends an image, or any other file as a document
curl -d 'Yes' {{base}}/cli/31612345678/tap                      # the customer taps the newest button with this text
curl -d 'On my way' {{base}}/cli/31612345678/business-app       # the business writes from the WhatsApp Business app (smb_message_echoes), -F file=@... works too
curl -d 'Sanne de Vries' {{base}}/cli/31612345678/name          # set the customer's profile name (also before the first message)
curl -X POST {{base}}/cli/31612345678/age                       # make the customer's last message 25 hours old: closes the service window
curl -d 48 {{base}}/cli/31612345678/age                         # ... or any number of hours old
curl -d on {{base}}/cli/31612345678/fail-outgoing               # every message to this customer fails with 131026 (off to undo)
curl -X DELETE {{base}}/cli/31612345678                         # delete the conversation
```

The customer commands (messages, files and taps) take `?wait=<seconds>`, up to 60. With it, the command returns once the app has replied through the Graph API and then sent nothing for a second. If no reply comes, it returns when the time is up and says so. The output starts at the customer's message and includes everything after it. Without `wait` the command returns at once.

A conversation prints like this:

```
Customer        Sanne de Vries, +31612345678 (user id NL.4123...)
Service window  open

2026-12-08 14:02:11  customer      Hi, is my order ready?
2026-12-08 14:02:12  business      [template]  (read)
                                   Order update
                                   Your order 1234 ships today.
                                   [Track order] [Help]
2026-12-08 14:02:20  customer      tapped [Track order]
2026-12-08 14:02:21  business      It arrives tomorrow.  (failed (#131047) Re-engagement message)
```

`customer` is the customer and `business` is the app, through the Graph API. `business app` is the business in the WhatsApp Business app. Messages from the app show their status: `accepted`, `sent`, `delivered`, `read` or `failed` with the error. `[Buttons]` can be tapped with `/tap`. Media shows a `media:` URL you can download with curl.

## Templates

```sh
curl {{base}}/cli/templates                                     # all templates with status, language, header, body, footer and buttons
curl -d 'body=Hi {{1}}, your order {{2}} ships today.' -d 'header=Order update' -d footer=Thanks -d 'button=Track order' -d button=Help {{base}}/cli/templates/order_update
curl -X POST {{base}}/cli/templates/order_update/approve        # sends message_template_status_update
curl -d INVALID_FORMAT {{base}}/cli/templates/order_update/reject   # the body is the reason, INVALID_FORMAT when empty
curl -X DELETE {{base}}/cli/templates/order_update
```

Creating a template replaces any template with that name. Only `body` is required, and `button` can be repeated for quick reply buttons. Templates made here are approved straight away and match any language code. Templates the app creates through the Graph API start as `PENDING`. Approve and reject apply to every language of the template. Template fields are form encoded, so use `--data-urlencode` instead of `-d` for text that contains `&`, `+` or `%`.

## Webhooks

```sh
curl {{base}}/cli/webhooks              # the newest 20 webhooks: id, time, status, kind, customer, error
curl '{{base}}/cli/webhooks?last=100'   # the newest 100 (whatsapp-dev keeps 500)
curl {{base}}/cli/webhooks/12           # webhook #12 with its JSON payload
curl -X POST {{base}}/cli/webhooks/verify   # the hub.challenge GET Meta does when you save the webhook URL
```

Webhook statuses are `delivered` (the app answered 2xx/3xx), `failed` (it didn't, after retries at 2, 5 and 15 seconds), `sending` and `held` (Meta is unreachable).

## Account and Meta

```sh
curl -X POST {{base}}/cli/signup                    # finish Embedded Signup: PARTNER_ADDED, and prints a code for the app to exchange
curl -d no-history {{base}}/cli/signup              # ... with the business declining to share its chat history
curl -X POST {{base}}/cli/disconnect                # the business disconnects the app (PARTNER_REMOVED); business tokens are revoked
curl -d CHANGE_NUMBER {{base}}/cli/disconnect       # ... with a reason: ACCOUNT_DISCONNECTED, BUSINESS_DOWNGRADE, CHANGE_NUMBER, COMPANION_INACTIVITY, PRIMARY_INACTIVITY, USER_RE_REGISTERED
curl -X POST {{base}}/cli/offboard                  # the business moves the WhatsApp Business app to a new phone (ACCOUNT_OFFBOARDED)
curl -d on {{base}}/cli/meta-unreachable            # Graph answers 503 (error code 2) and webhooks are held; off delivers them in order
curl -X POST {{base}}/cli/reset                     # delete all conversations, templates, media and webhooks and undo the onboarding
```

After `disconnect` or `offboard`, sends fail with 133010 until `signup`. Reset keeps the identifiers and secrets and brings back the `hello_world` template.

## Behaviour to know when testing

- Every message the app sends goes through `sent`, `delivered` and `read`, two seconds apart, each with a status webhook.
- About 20% of delivered webhooks arrive a second time, as with Meta, so the app has to deduplicate them by message id.
- Free-form messages fail with 131047 unless the customer wrote in the last 24 hours (see `/age`). Templates still go through.
- A template that isn't `APPROVED` gets HTTP 404 with error 132001.
- The app sends as it would to Meta, e.g. `curl -H 'Authorization: Bearer <graph token>' -H 'Content-Type: application/json' -d '{"messaging_product":"whatsapp","to":"31612345678","type":"text","text":{"body":"Hi"}}' {{base}}/v21.0/<phone number id>/messages`.
