import { useEffect } from "react";
import { useCloudCp } from "../hooks/useCloudCp";
import { useCloudOffering } from "../hooks/useCloudOffering";
import { useSettings, type Settings } from "../hooks/useSettings";
import type { CloudCpUsageLimitHandoff } from "../lib/cloud-cp/types";

/** The most fallback agents the control plane keeps. */
const MAX_FALLBACK_AGENTS = 8;

/**
 * The user's usage-limit settings as the control plane takes them: the
 * fallback agents it cannot switch a Chat session to are left out, in order,
 * so one agent only this computer runs does not refuse the whole choice.
 */
export function cloudUsageLimitHandoff(
	settings: Pick<Settings, "accountHandoff" | "limitAgentFallbacks">,
	cloud: { agentSwitchHarnesses: string[]; chatHarnesses: string[] },
): CloudCpUsageLimitHandoff {
	const fallbackAgents = (settings.limitAgentFallbacks ?? [])
		.filter((agent) => cloud.agentSwitchHarnesses.includes(agent) && cloud.chatHarnesses.includes(agent))
		.slice(0, MAX_FALLBACK_AGENTS);
	return { accountHandoff: settings.accountHandoff ?? false, fallbackAgents };
}

/**
 * Keeps the control plane's copy of the user's "Move to another account at a
 * usage limit" and "Switch agent at a usage limit" settings current
 * (PUT /me/usage-limit-handoff), so their Cloud Chat sessions follow them. It
 * sends them when the user connects to Cloud and each time they change. A
 * control plane without the route answers an error that is ignored: its
 * sessions wait for the limit's reset, as before.
 */
export function CloudUsageLimitHandoffSync() {
	const { client, ready, baseUrl, userId } = useCloudCp();
	const { settings } = useSettings();
	const offering = useCloudOffering();
	const choice =
		settings && offering.loaded && !offering.isError
			? JSON.stringify(cloudUsageLimitHandoff(settings, offering))
			: null;
	useEffect(() => {
		if (!ready || choice === null) return;
		const controller = new AbortController();
		client
			.putUsageLimitHandoff(JSON.parse(choice) as CloudCpUsageLimitHandoff, { signal: controller.signal })
			.catch(() => undefined);
		return () => controller.abort();
	}, [client, ready, baseUrl, userId, choice]);
	return null;
}
