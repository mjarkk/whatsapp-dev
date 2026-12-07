// whatsapp-dev stand-in for https://connect.facebook.net/en_US/sdk.js, limited to what Embedded Signup uses.
;(function () {
	if (window.FB && window.FB.__whatsappDev) return

	var sdkOrigin = new URL(document.currentScript.src).origin
	var appId = null
	var version = "v21.0"

	function noop() {}

	window.FB = {
		__whatsappDev: true,
		init: function (options) {
			appId = options.appId
			if (options.version) version = options.version
		},
		getLoginStatus: function (callback) {
			callback({ status: "unknown", authResponse: null })
		},
		getAuthResponse: function () {
			return null
		},
		logout: function (callback) {
			if (callback) callback({ status: "unknown", authResponse: null })
		},
		login: function (callback, options) {
			options = options || {}
			if (!appId) {
				console.error("FB.login() called before FB.init().")
				return
			}

			var params = new URLSearchParams({
				client_id: appId,
				config_id: options.config_id || "",
				response_type: options.response_type || "token",
				override_default_response_type: String(!!options.override_default_response_type),
				extras: JSON.stringify(options.extras || {}),
				display: "popup",
				opener_origin: window.location.origin,
			})
			var popup = window.open(
				sdkOrigin + "/" + version + "/dialog/oauth?" + params.toString(),
				"whatsapp_dev_embedded_signup",
				"width=620,height=760",
			)

			var done = false
			function finish(response) {
				if (done) return
				done = true
				window.removeEventListener("message", onMessage)
				clearInterval(closedPoll)
				callback(response)
			}
			function onMessage(event) {
				if (event.origin !== sdkOrigin || typeof event.data !== "string") return
				try {
					var data = JSON.parse(event.data)
					if (data.type === "WHATSAPP_DEV_FB_LOGIN") finish(data.response)
				} catch (e) {}
			}

			if (!popup) {
				finish({ status: "unknown", authResponse: null })
				return
			}
			window.addEventListener("message", onMessage)
			var closedPoll = setInterval(function () {
				// The popup's last messages can still be queued when it closes.
				if (popup.closed) setTimeout(function () {
					finish({ status: "unknown", authResponse: null })
				}, 300)
			}, 500)
		},
		AppEvents: { logEvent: noop, logPageView: noop },
		Event: { subscribe: noop, unsubscribe: noop },
		XFBML: { parse: noop },
	}

	if (typeof window.fbAsyncInit === "function") setTimeout(window.fbAsyncInit, 0)
})()
