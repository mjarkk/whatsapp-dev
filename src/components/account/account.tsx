import { createSignal, For, Show, type JSX } from "solid-js"
import { post } from "@/services/fetch"
import { toast } from "@/services/toast"
import { info } from "@/services/state"
import { account as data, setAccount as setData } from "@/services/account"
import { displayNumber, formatDate } from "@/lib/format"
import { cn } from "@/lib/utils"
import { reducedMotion } from "@/lib/motion"
import { Sidebar, SidebarHeader, Switch } from "../shell/nav"
import { CopyIcon, ExternalIcon } from "../shell/icons"
import { DeliveryList } from "../conversations/webhooks"

const disconnectReasons: Array<[string, string]> = [
	["", "Business tapped Disconnect in the WhatsApp Business app"],
	["PRIMARY_INACTIVITY", "Phone unused for 14 days (PRIMARY_INACTIVITY)"],
	["COMPANION_INACTIVITY", "Companion device unused for 30 days"],
	["ACCOUNT_DISCONNECTED", "Account deleted or enforcement"],
	["CHANGE_NUMBER", "Business changed its number"],
	["USER_RE_REGISTERED", "Re-registered on a new device"],
	["BUSINESS_DOWNGRADE", "Number moved to the consumer WhatsApp app"],
]

const OFFBOARDED = "ACCOUNT_OFFBOARDED"

const card = "rounded-2xl bg-white border border-line p-5 scroll-mt-6"

export function Account() {
	const [reason, setReason] = createSignal("")
	const [reveal, setReveal] = createSignal(false)

	const act = async (path: string, body: object = {}) => {
		const response = await post(path, body)
		setData(await response.json())
	}

	const reset = async () => {
		if (
			!confirm(
				"Delete every conversation, template, media file and webhook, and undo the onboarding?",
			)
		)
			return
		await post("/api/reset", {})
		toast.success("Everything is reset")
	}

	const account = () => data()?.account
	const connected = () => !data()?.disconnected
	const offboarded = () => account()?.disconnectedEvent === OFFBOARDED
	const connection = () => {
		if (offboarded()) {
			return {
				title: "Offboarded",
				detail: `Since ${formatDate(account()!.disconnectedAt)} · ACCOUNT_OFFBOARDED: the business moved the WhatsApp Business app to a new phone`,
			}
		}
		if (data()?.disconnected) {
			const a = account()!
			return {
				title: "Disconnected",
				detail: `Since ${formatDate(a.disconnectedAt)}${a.disconnectedReason ? ` · ${a.disconnectedReason}` : ""}`,
			}
		}
		if (account()?.onboardedAt) {
			return {
				title: "Connected with coexistence",
				detail: `Since ${formatDate(account()!.onboardedAt)} · the business also uses the WhatsApp Business app`,
			}
		}
		return {
			title: "Not onboarded with Embedded Signup",
			detail: "The number works with the Cloud API only.",
		}
	}

	const secret = (value: string) =>
		reveal() ? value : "•••••••••••• " + value.slice(-4)
	const revealButton = () => (
		<button
			type="button"
			onClick={() => setReveal((v) => !v)}
			class="h-8 px-2 rounded-md bg-transparent text-teal-700 font-medium cursor-pointer hover:bg-paper"
		>
			{reveal() ? "Hide" : "Show"}
		</button>
	)

	return (
		<>
			<Sidebar class="hidden md:flex">
				<SidebarHeader active="account" title="Account" />
				<nav aria-label="Account sections" class="flex flex-col px-2">
					<SectionLink to="connection" label="Connection">
						<Pill ok={connected()}>
							{connected() ? "Connected" : "Disconnected"}
						</Pill>
					</SectionLink>
					<SectionLink to="identifiers" label="Identifiers and secrets" />
					<SectionLink to="simulate" label="Simulate failures">
						<Show when={data()?.metaUnreachable}>
							<span class="flex anim-pop">
								<Pill ok={false}>Meta down</Pill>
							</span>
						</Show>
					</SectionLink>
					<SectionLink to="other-webhooks" label="Other webhooks" />
					<SectionLink to="reset" label="Reset" />
				</nav>
				<div class="mt-auto p-4 border-t border-line flex flex-col gap-1">
					<span class="font-semibold">{info.displayName}</span>
					<span class="font-mono text-xs text-stone-600">
						{displayNumber(info.phoneNumber)}
					</span>
				</div>
			</Sidebar>

			<main class="vt-detail flex-1 min-w-0 h-full overflow-y-auto box-border">
				<div class="md:hidden bg-panel border-b border-line">
					<SidebarHeader active="account" title="Account" />
				</div>
				<div class="max-w-[760px] mx-auto p-4 md:p-8 pb-12 flex flex-col gap-5">
					<section id="connection" class={cn(card, "flex flex-col gap-3.5")}>
						<div class="flex items-center gap-3 flex-wrap">
							<span
								class={cn(
									"w-3 h-3 shrink-0 rounded-full transition-colors duration-300",
									connected() ? "bg-teal-700" : "bg-red-700",
								)}
							/>
							<div class="flex-1 min-w-[220px] flex flex-col gap-0.5">
								<h2 class="m-0 text-[17px] font-bold">{connection().title}</h2>
								<span class="text-[13px] text-stone-600">
									{connection().detail}
								</span>
							</div>
							<a
								href="/embedded-signup.html"
								target="_blank"
								class="flex items-center gap-1.5 h-10 md:h-9 px-3 rounded-lg border border-field text-stone-900 no-underline hover:bg-paper"
							>
								Try Embedded Signup <ExternalIcon size={14} />
							</a>
						</div>
						<dl class="m-0 grid grid-cols-1 sm:grid-cols-3 gap-3">
							<Stat
								label="Webhooks subscribed"
								value={account()?.subscribedAt ? "Yes" : "No"}
							/>
							<Stat
								label="Contacts synced"
								value={formatDate(account()?.stateSyncedAt ?? null)}
							/>
							<Stat
								label="History synced"
								value={`${formatDate(account()?.historySyncedAt ?? null)}${account()?.shareHistory ? " · shared" : ""}`}
							/>
						</dl>
					</section>

					<section id="identifiers" class={cn(card, "pb-3")}>
						<h2 class="m-0 mb-2 text-[17px] font-bold">
							Identifiers and secrets
						</h2>
						<Row label="Display name" value={info.displayName} mono={false} />
						<Row
							label="Phone number"
							value={displayNumber(info.phoneNumber)}
							copy={info.phoneNumber}
						/>
						<Row label="Phone number id" value={info.phoneNumberID} />
						<Row label="WABA id" value={info.wabaID} />
						<Row label="App id" value={info.appID} />
						<Row label="Business portfolio" value={info.businessID} />
						<Row label="Webhook URL" value={info.webhookURL} />
						<Row label="Webhook verify token" value={info.webhookVerifyToken} />
						<Row
							label="App secret"
							value={secret(info.appSecret)}
							copy={info.appSecret}
							extra={revealButton()}
						/>
						<Row
							label="Graph token"
							value={secret(info.graphToken)}
							copy={info.graphToken}
							extra={revealButton()}
						/>
					</section>

					<section id="simulate" class={cn(card, "flex flex-col gap-4")}>
						<h2 class="m-0 text-[17px] font-bold">Simulate failures</h2>
						<button
							type="button"
							role="switch"
							aria-checked={data()?.metaUnreachable ?? false}
							onClick={() =>
								act("/api/account/meta-unreachable", {
									unreachable: !data()?.metaUnreachable,
								})
							}
							class="flex items-center gap-4 p-0 bg-transparent text-left text-stone-900 cursor-pointer active:transform-none"
						>
							<span class="flex-1 flex flex-col gap-0.5">
								<span class="font-semibold">Meta is unreachable</span>
								<span class="text-[13px] text-stone-600">
									The Graph API answers 503 and webhooks are held until it is
									back · {data()?.heldWebhooks ?? 0} held
								</span>
							</span>
							<Switch on={data()?.metaUnreachable ?? false} danger />
						</button>
						<div class="h-px bg-[#f0ebe1]" />
						<Show
							when={data()?.disconnected}
							fallback={
								<div class="flex flex-wrap items-end gap-3 anim-fade-in">
									<div class="flex-1 min-w-[240px] flex flex-col gap-1.5">
										<label for="disconnect-reason" class="font-semibold">
											Disconnect the business
										</label>
										<select
											id="disconnect-reason"
											value={reason()}
											onChange={(e) => setReason(e.currentTarget.value)}
											class="h-10 px-2 rounded-lg border border-field bg-white"
										>
											<optgroup label="PARTNER_REMOVED">
												<For each={disconnectReasons}>
													{([value, label]) => (
														<option value={value}>{label}</option>
													)}
												</For>
											</optgroup>
											<optgroup label="ACCOUNT_OFFBOARDED">
												<option value={OFFBOARDED}>
													Moved the WhatsApp Business app to a new phone
												</option>
											</optgroup>
										</select>
									</div>
									<button
										type="button"
										onClick={() =>
											reason() === OFFBOARDED
												? act("/api/account/offboard")
												: act("/api/account/disconnect", { reason: reason() })
										}
										class="h-10 px-4 rounded-lg border border-red-200 bg-red-50 text-red-800 font-semibold cursor-pointer hover:bg-red-100"
									>
										Disconnect
									</button>
								</div>
							}
						>
							<div class="flex items-center gap-3 flex-wrap anim-fade-in">
								<span class="flex-1 min-w-[220px]">
									{offboarded()
										? "The business moved the WhatsApp Business app to a new phone. Reconnecting onboards it again and also sends ACCOUNT_RECONNECTED."
										: "The business is disconnected. Reconnecting onboards it again."}
								</span>
								<button
									type="button"
									onClick={() => act("/api/account/reconnect")}
									class="h-10 px-4 rounded-lg bg-teal-700 text-white font-semibold cursor-pointer hover:bg-teal-800"
								>
									Reconnect
								</button>
							</div>
						</Show>
					</section>

					<section id="other-webhooks" class={cn(card, "flex flex-col gap-3")}>
						<div>
							<h2 class="m-0 text-[17px] font-bold">Other webhooks</h2>
							<p class="m-0 mt-1 text-[13px] text-stone-600">
								Template reviews, account updates, history and contact syncs,
								newest first. Webhooks about a customer are in their chat.
							</p>
						</div>
						<DeliveryList phoneNumber="" />
					</section>

					<section
						id="reset"
						class={cn(card, "flex flex-wrap items-center gap-3")}
					>
						<div class="flex-1 min-w-[240px] flex flex-col gap-0.5">
							<h2 class="m-0 text-[17px] font-bold">Reset everything</h2>
							<p class="m-0 text-[13px] text-stone-600">
								Deletes all conversations, templates, media and the webhook log,
								and undoes the Embedded Signup onboarding, so tokens it issued
								stop working. The identifiers and secrets above stay.
							</p>
						</div>
						<button
							type="button"
							onClick={reset}
							class="h-10 px-4 rounded-lg border border-red-200 bg-red-50 text-red-800 font-semibold cursor-pointer hover:bg-red-100"
						>
							Reset everything
						</button>
					</section>
				</div>
			</main>
		</>
	)
}

function SectionLink(props: {
	to: string
	label: string
	children?: JSX.Element
}) {
	// The hash routes sections, so jumping to a card scrolls instead of changing the hash.
	const onClick = (e: MouseEvent) => {
		e.preventDefault()
		const card = document.getElementById(props.to)
		if (!card) return
		card.scrollIntoView({ behavior: reducedMotion() ? "instant" : "smooth" })
		if (!reducedMotion()) {
			card.animate(
				[
					{ boxShadow: "0 0 0 3px rgb(15 118 110 / 0.35)" },
					{ boxShadow: "0 0 0 0 rgb(15 118 110 / 0)" },
				],
				{
					duration: 1200,
					delay: 250,
					easing: "ease-out",
				},
			)
		}
	}
	return (
		<a
			href={`#${props.to}`}
			onClick={onClick}
			class="flex items-center gap-2.5 px-2.5 py-2.5 rounded-lg text-stone-900 no-underline hover:bg-selected"
		>
			<span class="flex-1">{props.label}</span>
			{props.children}
		</a>
	)
}

function Pill(props: { ok: boolean; children: JSX.Element }) {
	return (
		<span
			class={cn(
				"text-[11px] font-semibold px-2 py-0.5 rounded-full transition-colors duration-300",
				props.ok ? "bg-teal-100 text-teal-800" : "bg-red-100 text-red-800",
			)}
		>
			{props.children}
		</span>
	)
}

function Stat(props: { label: string; value: string }) {
	return (
		<div class="p-3 rounded-xl bg-panel">
			<dt class="text-xs text-stone-600">{props.label}</dt>
			<dd class="m-0 mt-1 font-semibold">{props.value}</dd>
		</div>
	)
}

function Row(props: {
	label: string
	value: string
	mono?: boolean
	copy?: string
	extra?: JSX.Element
}) {
	const copyValue = async () => {
		await navigator.clipboard.writeText(props.copy ?? props.value)
		toast.success(`${props.label} copied`)
	}
	return (
		<div class="flex flex-wrap sm:flex-nowrap items-center gap-x-3 gap-y-0.5 py-2 border-t border-[#f0ebe1]">
			<span class="w-full sm:w-44 shrink-0 text-stone-600">{props.label}</span>
			<span
				class={cn(
					"flex-1 min-w-0 break-all",
					props.mono !== false && "font-mono text-[13px]",
				)}
			>
				{props.value}
			</span>
			{props.extra}
			<button
				type="button"
				aria-label={`Copy ${props.label}`}
				title="Copy"
				onClick={copyValue}
				class="w-9 h-9 md:w-8 md:h-8 shrink-0 rounded-md bg-transparent text-stone-600 flex items-center justify-center cursor-pointer hover:bg-paper"
			>
				<CopyIcon size={15} />
			</button>
		</div>
	)
}
