import { Button } from "@/components/ui/button"
import { Label } from "@/components/ui/label"
import { fetch, post } from "@/services/fetch"
import { State } from "@/services/state"
import { useEventsStore } from "@/services/events"
import { useEffect, useState } from "react"
import { OpenCloseButton } from "../openCloseButton"

interface AccountResponse {
	account: {
		onboardedAt: string | null
		disconnectedAt: string | null
		subscribedAt: string | null
		shareHistory: boolean
		historySyncedAt: string | null
		stateSyncedAt: string | null
		disconnectedReason: string
	}
	disconnected: boolean
	metaUnreachable: boolean
	heldWebhooks: number
}

const disconnectReasons: Array<[string, string]> = [
	["", "Business tapped Disconnect in the WhatsApp Business app"],
	["PRIMARY_INACTIVITY", "Phone unused for 14 days (PRIMARY_INACTIVITY)"],
	["COMPANION_INACTIVITY", "Companion device unused for 30 days"],
	["ACCOUNT_DISCONNECTED", "Account deleted or enforcement"],
	["CHANGE_NUMBER", "Business changed its number"],
	["USER_RE_REGISTERED", "Re-registered on a new device"],
	["BUSINESS_DOWNGRADE", "Number moved to the consumer WhatsApp app"],
]

function formatDate(value: string | null) {
	return value ? new Date(value).toLocaleString() : "never"
}

export function Account({ state }: { state: State }) {
	const [open, setOpen] = useState(true)
	const [data, setData] = useState<AccountResponse>()
	const [reason, setReason] = useState("")
	const version = useEventsStore((s) => s.versions.account)

	const getData = async () => {
		const response = await fetch("/api/account")
		setData(await response.json())
	}

	useEffect(() => {
		getData()
	}, [version])

	const act = async (path: string, body: any = {}) => {
		const response = await post(path, body)
		setData(await response.json())
	}

	const account = data?.account
	let connection = "Not onboarded with Embedded Signup (the static graph token works)"
	if (data?.disconnected) {
		connection = `Disconnected ${formatDate(account!.disconnectedAt)}${
			account!.disconnectedReason ? ` (${account!.disconnectedReason})` : ""
		}`
	} else if (account?.onboardedAt) {
		connection = `Connected with coexistence since ${formatDate(account.onboardedAt)}`
	}

	return (
		<>
			<h2 m-6 mb-0 flex flex-wrap gap-4 justify-between items-center>
				<span inline-flex items-center>
					<OpenCloseButton open={open} setOpen={setOpen} /> Meta
				</span>
				<Button asChild variant="secondary">
					<a href="/embedded-signup.html" target="_blank">
						Try Embedded Signup
					</a>
				</Button>
			</h2>

			{open && data ? (
				<div p-4 flex flex-col gap-4>
					<div text-sm>
						<p m-0 font-bold>
							{connection}
						</p>
						<p m-0 text-zinc-400>
							Webhooks subscribed (subscribed_apps):{" "}
							{account?.subscribedAt ? "yes" : "no"} · contacts synced:{" "}
							{formatDate(account!.stateSyncedAt)} · history synced:{" "}
							{formatDate(account!.historySyncedAt)} (shared:{" "}
							{account?.shareHistory ? "yes" : "no"})
						</p>
						<p m-0 text-zinc-500>
							App id {state.appID} · app secret {state.appSecret} · business
							portfolio {state.businessID}
						</p>
					</div>

					<div flex flex-wrap gap-4 items-end>
						{data.disconnected ? (
							<Button onClick={() => act("/api/account/reconnect")}>
								Reconnect
							</Button>
						) : (
							<>
								<div flex flex-col gap-1>
									<Label htmlFor="disconnectReason">Disconnect reason</Label>
									<select
										id="disconnectReason"
										value={reason}
										onChange={(e) => setReason(e.target.value)}
										bg-zinc-800
										text-white
										rounded
										h-9
										px-2
									>
										{disconnectReasons.map(([value, label]) => (
											<option key={value} value={value}>
												{label}
											</option>
										))}
									</select>
								</div>
								<Button
									variant="destructive"
									onClick={() => act("/api/account/disconnect", { reason })}
								>
									Disconnect
								</Button>
							</>
						)}

						<label flex items-center gap-2 h-9>
							<input
								type="checkbox"
								checked={data.metaUnreachable}
								onChange={(e) =>
									act("/api/account/meta-unreachable", {
										unreachable: e.target.checked,
									})
								}
							/>
							Meta unreachable (Graph answers 503, webhooks are held)
							{data.metaUnreachable ? ` · ${data.heldWebhooks} held` : ""}
						</label>
					</div>
				</div>
			) : undefined}
		</>
	)
}
