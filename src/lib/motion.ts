import {
	createEffect,
	createSignal,
	on,
	onCleanup,
	onMount,
	type Accessor,
} from "solid-js"

const reducedQuery = window.matchMedia("(prefers-reduced-motion: reduce)")
// The CSS override in global.css does not reach the Web Animations API or scroll behavior.
export const reducedMotion = () => reducedQuery.matches

const ease = "cubic-bezier(0.2, 0.8, 0.2, 1)"

// Returns className only for rows created after the first render, so opening a list does not animate every row.
export function createEntrance(className: string) {
	let ready = false
	onMount(() => (ready = true))
	return () => (ready ? className : undefined)
}

// Stays true for ms after open turns false, so the content can play its exit animation.
export function createPresence(open: Accessor<boolean>, ms = 220) {
	const [mounted, setMounted] = createSignal(open())
	createEffect(() => {
		if (open()) {
			setMounted(true)
			return
		}
		const timer = setTimeout(() => setMounted(false), reducedMotion() ? 0 : ms)
		onCleanup(() => clearTimeout(timer))
	})
	return mounted
}

// change must update the DOM synchronously; el then grows or shrinks to its new height.
export function animateHeight(el: HTMLElement, change: () => void) {
	const from = el.offsetHeight
	change()
	const to = el.offsetHeight
	if (from === to || reducedMotion()) return
	el.animate([{ height: `${from}px` }, { height: `${to}px` }], {
		duration: 220,
		easing: ease,
	})
}

// Slides the [data-row] children of a positioned scroller from their old place to their new one whenever items changes.
// Rows that appear fade in; only rows in view animate, so long lists stay cheap.
export function flipRows(
	scroller: () => HTMLElement | undefined,
	items: Accessor<unknown>,
) {
	let last = new Map<Element, number>()
	createEffect(
		on(items, () => {
			const el = scroller()
			if (!el) return
			// Rows of a hidden list all sit at 0, which would make every row slide when it shows again.
			if (!el.offsetParent) {
				last = new Map()
				return
			}
			const animate = last.size > 0 && !reducedMotion()
			const viewTop = el.scrollTop
			const viewBottom = viewTop + el.clientHeight
			const next = new Map<Element, number>()
			for (const row of el.querySelectorAll<HTMLElement>("[data-row]")) {
				const top = row.offsetTop
				next.set(row, top)
				if (!animate) continue
				const inView = (y: number) =>
					y + row.offsetHeight > viewTop && y < viewBottom
				const before = last.get(row)
				if (before === undefined) {
					if (inView(top))
						row.animate([{ opacity: 0 }, { opacity: 1 }], {
							duration: 200,
							easing: ease,
						})
				} else if (before !== top && (inView(top) || inView(before))) {
					row.animate(
						[
							{ transform: `translateY(${before - top}px)` },
							{ transform: "none" },
						],
						{
							duration: 280,
							easing: ease,
						},
					)
				}
			}
			last = next
		}),
	)
}
