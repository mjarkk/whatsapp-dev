/* @refresh reload */
import "@unocss/reset/tailwind.css"
import "./global.css"
import "virtual:uno.css"

import { render } from "solid-js/web"
import { App } from "./pages/App"
import { Toaster } from "./services/toast"

render(
	() => (
		<>
			<App />
			<Toaster />
		</>
	),
	document.getElementById("root")!,
)
