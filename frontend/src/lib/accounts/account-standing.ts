import {
	AppealState,
	StandingLevel,
	ViolationState,
	ViolationSubject,
} from "../backend/bridge"
import type { AccountViolation } from "../backend/bridge"

export type StandingTone = "success" | "warning" | "danger"

interface StandingMeterLevel {
	level: StandingLevel
	label: string
	tone: StandingTone
}

// The meter goes from the worst level before a ban to all good, as the Roblox
// Safety dashboard shows it.
export const standingMeterLevels: StandingMeterLevel[] = [
	{ level: StandingLevel.StandingCritical, label: "Critical", tone: "danger" },
	{ level: StandingLevel.StandingAtRisk, label: "At risk", tone: "warning" },
	{ level: StandingLevel.StandingFair, label: "Fair", tone: "warning" },
	{ level: StandingLevel.StandingAllGood, label: "All good", tone: "success" },
]

export function standingLabel(level: StandingLevel): string {
	if (level === StandingLevel.StandingBanned) return "Banned"
	return (
		standingMeterLevels.find((meterLevel) => meterLevel.level === level)?.label ??
		"Unknown"
	)
}

export function standingTone(level: StandingLevel): StandingTone | "muted" {
	if (level === StandingLevel.StandingBanned) return "danger"
	return (
		standingMeterLevels.find((meterLevel) => meterLevel.level === level)?.tone ??
		"muted"
	)
}

// isStandingAtRisk is true for the levels where Roblox can soon ban the
// account, so that the account list warns about it.
export function isStandingAtRisk(level: StandingLevel): boolean {
	return (
		level === StandingLevel.StandingAtRisk ||
		level === StandingLevel.StandingCritical
	)
}

export const violationSubjectLabels: Record<ViolationSubject, string> = {
	[ViolationSubject.$zero]: "Content",
	[ViolationSubject.ViolationBehavior]: "Behavior",
	[ViolationSubject.ViolationChat]: "Chat message",
	[ViolationSubject.ViolationVoice]: "Voice chat",
	[ViolationSubject.ViolationAvatar]: "Avatar",
	[ViolationSubject.ViolationProfile]: "Profile",
	[ViolationSubject.ViolationLook]: "Look",
	[ViolationSubject.ViolationBundle]: "Bundle",
	[ViolationSubject.ViolationAudio]: "Audio",
	[ViolationSubject.ViolationImage]: "Image",
	[ViolationSubject.ViolationVideo]: "Video",
	[ViolationSubject.ViolationModel]: "Model",
	[ViolationSubject.ViolationMesh]: "Mesh",
	[ViolationSubject.ViolationPlugin]: "Plugin",
	[ViolationSubject.ViolationAccessory]: "Accessory",
	[ViolationSubject.ViolationGame]: "Game",
	[ViolationSubject.ViolationContent]: "Content",
}

export const violationStateLabels: Record<ViolationState, string> = {
	[ViolationState.$zero]: "Active",
	[ViolationState.ViolationActive]: "Active",
	[ViolationState.ViolationAppealing]: "Appeal in review",
	[ViolationState.ViolationAppealAccepted]: "Appeal accepted",
	[ViolationState.ViolationAppealDenied]: "Appeal denied",
	[ViolationState.ViolationInactive]: "Inactive",
}

// violationName names what broke the rules, with the Roblox name of a kind
// that the app does not know, such as Place ID.
export function violationName(violation: AccountViolation): string {
	return violation.subjectName || violationSubjectLabels[violation.subject]
}

export const appealStateLabels: Record<AppealState, string> = {
	[AppealState.$zero]: "In review",
	[AppealState.AppealInReview]: "In review",
	[AppealState.AppealAccepted]: "Accepted",
	[AppealState.AppealDenied]: "Denied",
	[AppealState.AppealClosed]: "Closed",
}
