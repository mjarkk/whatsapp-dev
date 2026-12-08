import { presetWind, defineConfig } from "unocss"

export default defineConfig({
	presets: [presetWind()],
	theme: {
		colors: {
			paper: "#f3efe7",
			panel: "#f8f5ef",
			selected: "#ece6da",
			line: "#e2dccf",
			field: "#d6cfc1",
			chat: "#efe7dc",
			bubble: "#d9fdd3",
		},
		fontFamily: {
			mono: '"DM Mono", ui-monospace, monospace',
		},
	},
})
