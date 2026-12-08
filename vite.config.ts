import { defineConfig } from "vite"
import unocss from "unocss/vite"
import solid from "vite-plugin-solid"
import path from "path"

export default defineConfig({
	plugins: [unocss(), solid()],
	resolve: {
		alias: {
			"@": path.resolve(__dirname, "./src"),
		},
	},
	server: {
		port: 3001,
	},
})
