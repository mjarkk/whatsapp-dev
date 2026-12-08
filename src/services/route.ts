import { createSignal } from "solid-js"
import { reducedMotion } from "@/lib/motion"

export type Section = "chats" | "templates" | "account" | "api"

export interface Route {
	section: Section
	id?: number
}

const sections: Array<Section> = ["chats", "templates", "account", "api"]

function parse(hash: string): Route {
	const [section, id] = hash.replace(/^#\/?/, "").split("/")
	return {
		section: sections.includes(section as Section)
			? (section as Section)
			: "chats",
		id: id && !isNaN(Number(id)) ? Number(id) : undefined,
	}
}

// On a phone these sections show either their list or one item, so opening an item is a push.
const stacked: Array<Section> = ["chats", "templates"]

function direction(from: Route, to: Route) {
	if (from.section !== to.section || !stacked.includes(to.section))
		return undefined
	if (from.id === undefined && to.id !== undefined) return "forward"
	if (from.id !== undefined && to.id === undefined) return "back"
	return undefined
}

const [route, setRoute] = createSignal(parse(location.hash))
window.addEventListener("hashchange", () => {
	const next = parse(location.hash)
	if (!document.startViewTransition || reducedMotion()) {
		setRoute(next)
		return
	}
	const nav = direction(route(), next)
	if (nav) document.documentElement.dataset.nav = nav
	else delete document.documentElement.dataset.nav
	// A newer navigation skips this transition, which rejects ready; the route still updates.
	document.startViewTransition(() => setRoute(next)).ready.catch(() => {})
})

export { route }

export const href = (section: Section, id?: number) =>
	`#/${section}${id !== undefined ? `/${id}` : ""}`

export function navigate(section: Section, id?: number) {
	location.hash = href(section, id)
}

// replaceRoute neither adds a history entry nor runs a view transition.
export function replaceRoute(section: Section, id?: number) {
	history.replaceState(null, "", href(section, id))
	setRoute({ section, id })
}

const wideQuery = window.matchMedia("(min-width: 768px)")
const [wide, setWide] = createSignal(wideQuery.matches)
wideQuery.addEventListener("change", () => setWide(wideQuery.matches))

// wide is true from tablet size up, where lists and details sit side by side.
export { wide }
