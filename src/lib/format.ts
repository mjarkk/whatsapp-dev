const timeFormat = new Intl.DateTimeFormat(undefined, { timeStyle: "short" })
const weekdayFormat = new Intl.DateTimeFormat(undefined, { weekday: "long" })
const dateFormat = new Intl.DateTimeFormat(undefined, { dateStyle: "medium" })

function daysAgo(date: Date) {
	const start = (d: Date) =>
		new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime()
	return Math.round((start(new Date()) - start(date)) / 86_400_000)
}

export function formatClock(unix: number) {
	return timeFormat.format(new Date(unix * 1000))
}

// formatWhen is a list timestamp: the time today, then the day, then the date.
export function formatWhen(unix: number) {
	const date = new Date(unix * 1000)
	const days = daysAgo(date)
	if (days <= 0) return timeFormat.format(date)
	if (days === 1) return "Yesterday"
	if (days < 7) return weekdayFormat.format(date)
	return dateFormat.format(date)
}

export function formatDay(unix: number) {
	const date = new Date(unix * 1000)
	const days = daysAgo(date)
	if (days <= 0) return "Today"
	if (days === 1) return "Yesterday"
	return dateFormat.format(date)
}

export function formatDate(value: string | null) {
	return value ? new Date(value).toLocaleString() : "never"
}

export const displayNumber = (number: string) => (number ? "+" + number : "")

export const digitsOnly = (value: string) => value.replace(/\D/g, "")

export function initials(name: string) {
	const words = name.trim().split(/\s+/).filter(Boolean)
	if (words.length === 0) return "?"
	const first = words[0][0]
	const last = words.length > 1 ? words[words.length - 1][0] : ""
	return (first + last).toUpperCase()
}

const tints = ["#fde68a", "#bfdbfe", "#fbcfe8", "#bbf7d0", "#ddd6fe", "#fed7aa"]

export const tint = (id: number) => tints[id % tints.length]
