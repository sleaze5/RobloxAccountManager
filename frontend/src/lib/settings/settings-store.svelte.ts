import { accountBackend, MotionPreference } from "../backend/bridge"
import type {
	GameRegion,
	OnlineStatusScope,
	OnlineStatusSettings,
	TimestampFormat,
} from "../backend/bridge"
import { setMotionPreference } from "../shared/motion"
import type { NotificationCenter } from "../notifications/notification-center.svelte"
import { errorMessage } from "../shared/errors"

export type LoggingLevel = "trace" | "debug" | "info" | "warn" | "error"

export class SettingsStore {
	onlineStatus = $state<OnlineStatusSettings>({
		accounts: { enabled: true, intervalSeconds: 300 },
		profile: { enabled: true, intervalSeconds: 60 },
		social: { enabled: true, intervalSeconds: 60 },
	})
	busyOnlineStatus = $state(false)
	enabledLoggingLevels = $state<Record<LoggingLevel, boolean>>({
		debug: false,
		error: true,
		info: false,
		trace: false,
		warn: true,
	})
	timestampFormat = $state<TimestampFormat | null>(null)
	timestampHoverFormat = $state<TimestampFormat | null>(null)
	busyLevel = $state<LoggingLevel | "all" | null>(null)
	busyTimestampFormats = $state(false)
	motion = $state(MotionPreference.MotionSystem)
	busyMotion = $state(false)
	roValraEnabled = $state(true)
	roValraRegion = $state("")
	busyRoValra = $state(false)
	busyRoValraRegion = $state(false)
	rbxServersEnabled = $state(true)
	busyRBXServers = $state(false)
	serverRegions = $state<GameRegion[] | null>(null)
	serverRegionsFailed = $state(false)
	loadingServerRegions = $state(false)
	#notifications: NotificationCenter | null = null
	initialized = $state(false)
	error = $state("")

	async initialize(notifications: NotificationCenter): Promise<void> {
		this.#notifications = notifications
		this.error = ""
		try {
			const settings = await accountBackend.GetAppSettings()
			this.onlineStatus = settings.onlineStatus
			this.enabledLoggingLevels = { ...settings.enabledLoggingLevels } as Record<
				LoggingLevel,
				boolean
			>
			this.timestampFormat = settings.timestampFormats.shown
			this.timestampHoverFormat = settings.timestampFormats.hover
			this.motion = settings.motion
			setMotionPreference(settings.motion)
			this.roValraEnabled = settings.roValraEnabled
			this.roValraRegion = settings.roValraRegion
			this.rbxServersEnabled = settings.rbxServersEnabled
			if (settings.settingsRecovered) {
				notifications.show({
					id: "settings-recovered",
					title: "Settings reset",
					tone: "warning",
					message:
						"Could not read settings.json. The app reset the settings to defaults and kept the old file as storage/settings.json.bak.",
					durationMs: 0,
				})
			}
		} catch (error) {
			this.error = errorMessage(error, "Could not load the settings. Try again.")
		} finally {
			this.initialized = true
		}
		if (this.roValraEnabled) void this.loadServerRegions()
	}

	get preferredRegionLabel(): string {
		return (
			this.serverRegions?.find((region) => region.code === this.roValraRegion)
				?.name ?? this.roValraRegion
		)
	}

	async loadServerRegions(refresh = false): Promise<void> {
		if (
			!this.roValraEnabled ||
			this.loadingServerRegions ||
			(!refresh && this.serverRegions)
		) {
			return
		}
		this.loadingServerRegions = true
		this.serverRegionsFailed = false
		if (refresh) this.error = ""
		try {
			const regions = (await accountBackend.ListServerRegions(refresh)) ?? []
			this.serverRegions = regions
			this.serverRegionsFailed = false
			const code = this.roValraRegion
			if (code && !regions.some((region) => region.code === code)) {
				this.#notifications?.show({
					id: "rovalra-region-missing",
					title: "Preferred region unavailable",
					tone: "warning",
					message:
						"Your saved region is no longer listed by RoValra. Select another one in Settings under Integrations.",
					durationMs: 0,
				})
			} else {
				this.#notifications?.dismiss("rovalra-region-missing")
			}
		} catch (error) {
			this.serverRegionsFailed = true
			if (refresh) {
				this.error = errorMessage(
					error,
					"Could not refresh the regions. Try again.",
				)
			}
		} finally {
			this.loadingServerRegions = false
		}
	}

	async setOnlineStatusUpdates(
		scope: OnlineStatusScope,
		enabled: boolean,
		intervalSeconds: number,
	): Promise<void> {
		if (this.busyOnlineStatus) return
		this.busyOnlineStatus = true
		this.error = ""
		try {
			await accountBackend.SetOnlineStatusUpdates(scope, enabled, intervalSeconds)
			this.onlineStatus = {
				...this.onlineStatus,
				[scope]: { enabled, intervalSeconds },
			}
		} catch (error) {
			this.error = errorMessage(
				error,
				"Could not save the online status settings. Try again.",
			)
		} finally {
			this.busyOnlineStatus = false
		}
	}

	async setRoValraEnabled(enabled: boolean): Promise<void> {
		if (this.busyRoValra) return
		this.busyRoValra = true
		this.error = ""
		try {
			await accountBackend.SetRoValraEnabled(enabled)
			this.roValraEnabled = enabled
			if (enabled) void this.loadServerRegions()
		} catch (error) {
			this.error = errorMessage(
				error,
				"Could not save the RoValra setting. Try again.",
			)
		} finally {
			this.busyRoValra = false
		}
	}

	async setRBXServersEnabled(enabled: boolean): Promise<void> {
		if (this.busyRBXServers) return
		this.busyRBXServers = true
		this.error = ""
		try {
			await accountBackend.SetRBXServersEnabled(enabled)
			this.rbxServersEnabled = enabled
		} catch (error) {
			this.error = errorMessage(
				error,
				"Could not save the RBXServers setting. Try again.",
			)
		} finally {
			this.busyRBXServers = false
		}
	}

	async setRoValraRegion(code: string): Promise<void> {
		if (this.busyRoValraRegion || this.loadingServerRegions) return
		this.busyRoValraRegion = true
		this.error = ""
		try {
			await accountBackend.SetRoValraRegion(code)
			this.roValraRegion = code
			this.#notifications?.dismiss("rovalra-region-missing")
		} catch (error) {
			this.error = errorMessage(
				error,
				"Could not save the preferred region. Try again.",
			)
		} finally {
			this.busyRoValraRegion = false
		}
	}

	isLoggingLevelEnabled(level: LoggingLevel): boolean {
		return this.enabledLoggingLevels[level]
	}

	areAllLoggingLevelsEnabled(): boolean {
		return Object.values(this.enabledLoggingLevels).every(Boolean)
	}

	async setLoggingLevelEnabled(level: LoggingLevel, enabled: boolean): Promise<void> {
		if (this.busyLevel !== null) {
			return
		}
		const previous = this.enabledLoggingLevels
		this.busyLevel = level
		this.error = ""
		this.enabledLoggingLevels = { ...previous, [level]: enabled }
		try {
			await accountBackend.SetLoggingLevelEnabled(level, enabled)
		} catch (error) {
			this.enabledLoggingLevels = previous
			this.error = errorMessage(
				error,
				"Could not save the logging setting. Try again.",
			)
		} finally {
			this.busyLevel = null
		}
	}

	async setAllLoggingLevelsEnabled(enabled: boolean): Promise<void> {
		if (this.busyLevel !== null) {
			return
		}
		const previous = this.enabledLoggingLevels
		this.busyLevel = "all"
		this.error = ""
		this.enabledLoggingLevels = Object.fromEntries(
			Object.keys(previous).map((level) => [level, enabled]),
		) as Record<LoggingLevel, boolean>
		try {
			await accountBackend.SetAllLoggingLevelsEnabled(enabled)
		} catch (error) {
			this.enabledLoggingLevels = previous
			this.error = errorMessage(
				error,
				"Could not save the logging settings. Try again.",
			)
		} finally {
			this.busyLevel = null
		}
	}

	async setMotion(motion: MotionPreference): Promise<void> {
		if (this.busyMotion || motion === this.motion) return
		this.busyMotion = true
		this.error = ""
		try {
			await accountBackend.SetMotion(motion)
			this.motion = motion
			setMotionPreference(motion)
		} catch (error) {
			this.error = errorMessage(
				error,
				"Could not save the motion setting. Try again.",
			)
		} finally {
			this.busyMotion = false
		}
	}

	async setTimestampFormats(
		timestampFormat: string,
		timestampHoverFormat: string,
	): Promise<boolean> {
		if (this.busyTimestampFormats) {
			return false
		}
		this.busyTimestampFormats = true
		this.error = ""
		try {
			const formats = await accountBackend.SetTimestampFormats(
				timestampFormat,
				timestampHoverFormat,
			)
			this.timestampFormat = formats.shown
			this.timestampHoverFormat = formats.hover
			return true
		} catch (error) {
			this.error = errorMessage(
				error,
				"Could not save the timestamp formats. Try again.",
			)
			return false
		} finally {
			this.busyTimestampFormats = false
		}
	}
}

export const appSettings = new SettingsStore()
