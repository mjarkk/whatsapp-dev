import type { JSX } from "solid-js"

type P = { size?: number }

function Icon(props: P & { children: JSX.Element; strokeWidth?: number }) {
	return (
		<svg
			width={props.size ?? 18}
			height={props.size ?? 18}
			viewBox="0 0 24 24"
			fill="none"
			stroke="currentColor"
			stroke-width={props.strokeWidth ?? 2}
			stroke-linecap="round"
			stroke-linejoin="round"
			aria-hidden="true"
		>
			{props.children}
		</svg>
	)
}

export const ChatsIcon = (p: P) => (
	<Icon size={p.size}>
		<path d="M21 11.5a8.4 8.4 0 0 1-12.4 7.4L3 21l2.1-5.4A8.5 8.5 0 1 1 21 11.5z" />
	</Icon>
)
export const TemplatesIcon = (p: P) => (
	<Icon size={p.size}>
		<rect x="4" y="4" width="16" height="16" rx="2" />
		<path d="M8 9h8M8 13h8M8 17h5" />
	</Icon>
)
export const AccountIcon = (p: P) => (
	<Icon size={p.size}>
		<circle cx="12" cy="12" r="3" />
		<path d="M12 2v3M12 19v3M2 12h3M19 12h3M4.9 4.9l2.1 2.1M17 17l2.1 2.1M4.9 19.1 7 17M17 7l2.1-2.1" />
	</Icon>
)
export const CodeIcon = (p: P) => (
	<Icon size={p.size}>
		<path d="m8 8-5 4 5 4M16 8l5 4-5 4M13.5 5l-3 14" />
	</Icon>
)
export const PlusIcon = (p: P) => (
	<Icon size={p.size} strokeWidth={2.4}>
		<path d="M12 5v14M5 12h14" />
	</Icon>
)
export const ChevronLeftIcon = (p: P) => (
	<Icon size={p.size} strokeWidth={2.4}>
		<path d="m15 18-6-6 6-6" />
	</Icon>
)
export const ChevronRightIcon = (p: P) => (
	<Icon size={p.size} strokeWidth={2.4}>
		<path d="m9 18 6-6-6-6" />
	</Icon>
)
export const ChevronDownIcon = (p: P) => (
	<Icon size={p.size} strokeWidth={2.4}>
		<path d="m6 9 6 6 6-6" />
	</Icon>
)
export const SendIcon = (p: P) => (
	<Icon size={p.size} strokeWidth={2.4}>
		<path d="M5 12h14M13 6l6 6-6 6" />
	</Icon>
)
export const AttachIcon = (p: P) => (
	<Icon size={p.size}>
		<path d="m21 11-8.6 8.6a5 5 0 0 1-7-7L14 4a3.3 3.3 0 0 1 4.7 4.7l-8.6 8.6a1.7 1.7 0 0 1-2.4-2.4L15.6 7" />
	</Icon>
)
export const CopyIcon = (p: P) => (
	<Icon size={p.size}>
		<rect x="9" y="9" width="11" height="11" rx="2" />
		<path d="M5 15V5a2 2 0 0 1 2-2h8" />
	</Icon>
)
export const TrashIcon = (p: P) => (
	<Icon size={p.size}>
		<path d="M4 7h16M10 11v6M14 11v6M6 7l1 13h10l1-13M9 7V4h6v3" />
	</Icon>
)
export const CloseIcon = (p: P) => (
	<Icon size={p.size} strokeWidth={2.4}>
		<path d="M6 6l12 12M18 6 6 18" />
	</Icon>
)
export const ExternalIcon = (p: P) => (
	<Icon size={p.size}>
		<path d="M7 17 17 7M8 7h9v9" />
	</Icon>
)
export const DocumentIcon = (p: P) => (
	<Icon size={p.size}>
		<path d="M14 3H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9z" />
		<path d="M14 3v6h6" />
	</Icon>
)
