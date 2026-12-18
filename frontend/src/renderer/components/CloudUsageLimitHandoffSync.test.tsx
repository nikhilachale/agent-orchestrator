import { render } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import {
	CloudUsageLimitHandoffSync,
	cloudUsageLimitHandoff,
} from "./CloudUsageLimitHandoffSync";

type TestSettings = {
	accountHandoff?: boolean;
	limitAgentFallbacks?: string[];
};

const mocks = vi.hoisted(() => {
	const put = vi.fn();
	return {
		put,
		// One client for every render, as useCloudCp keeps it.
		client: { putUsageLimitHandoff: put },
		ready: true,
		settings: { accountHandoff: true, limitAgentFallbacks: ["codex"] } as
			| TestSettings
			| undefined,
		offering: {
			loaded: true,
			isError: false,
			agentSwitchHarnesses: [
				"claude-code",
				"codex",
				"cursor",
				"opencode",
				"agy",
			],
			chatHarnesses: ["claude-code", "codex", "cursor", "agy"],
		},
	};
});

vi.mock("../hooks/useCloudCp", () => ({
	useCloudCp: () => ({
		client: mocks.client,
		ready: mocks.ready,
		baseUrl: "https://cp.test",
		userId: "u1",
	}),
}));
vi.mock("../hooks/useSettings", () => ({
	useSettings: () => ({ settings: mocks.settings }),
}));
vi.mock("../hooks/useCloudOffering", () => ({
	useCloudOffering: () => mocks.offering,
}));

describe("cloudUsageLimitHandoff", () => {
	const cloud = {
		agentSwitchHarnesses: ["claude-code", "codex", "opencode"],
		chatHarnesses: ["claude-code", "codex"],
	};

	it("keeps the fallback agents Cloud can switch a Chat to, in order", () => {
		expect(
			cloudUsageLimitHandoff(
				{
					accountHandoff: true,
					limitAgentFallbacks: ["gemini", "codex", "opencode", "claude-code"],
				},
				cloud,
			),
		).toEqual({
			accountHandoff: true,
			fallbackAgents: ["codex", "claude-code"],
		});
	});

	it("is off for a daemon that predates the settings", () => {
		expect(cloudUsageLimitHandoff({}, cloud)).toEqual({
			accountHandoff: false,
			fallbackAgents: [],
		});
	});
});

describe("CloudUsageLimitHandoffSync", () => {
	beforeEach(() => {
		mocks.put
			.mockReset()
			.mockResolvedValue({ accountHandoff: true, fallbackAgents: ["codex"] });
		mocks.ready = true;
		mocks.settings = { accountHandoff: true, limitAgentFallbacks: ["codex"] };
		mocks.offering = { ...mocks.offering, loaded: true, isError: false };
	});

	it("sends the settings when connected and again only when they change", () => {
		const view = render(<CloudUsageLimitHandoffSync />);
		expect(mocks.put).toHaveBeenCalledTimes(1);
		expect(mocks.put.mock.calls[0][0]).toEqual({
			accountHandoff: true,
			fallbackAgents: ["codex"],
		});
		mocks.settings = { accountHandoff: true, limitAgentFallbacks: ["codex"] };
		view.rerender(<CloudUsageLimitHandoffSync />);
		expect(mocks.put).toHaveBeenCalledTimes(1);
		mocks.settings = {
			accountHandoff: false,
			limitAgentFallbacks: ["agy", "codex"],
		};
		view.rerender(<CloudUsageLimitHandoffSync />);
		expect(mocks.put).toHaveBeenCalledTimes(2);
		expect(mocks.put.mock.calls[1][0]).toEqual({
			accountHandoff: false,
			fallbackAgents: ["agy", "codex"],
		});
	});

	it("sends nothing before sign-in, the settings or the offering, and ignores a refusal", () => {
		mocks.ready = false;
		render(<CloudUsageLimitHandoffSync />).unmount();
		mocks.ready = true;
		mocks.settings = undefined;
		render(<CloudUsageLimitHandoffSync />).unmount();
		mocks.settings = { accountHandoff: true };
		mocks.offering = { ...mocks.offering, loaded: false };
		render(<CloudUsageLimitHandoffSync />).unmount();
		expect(mocks.put).not.toHaveBeenCalled();
		mocks.offering = { ...mocks.offering, loaded: true };
		mocks.put.mockRejectedValue(new Error("404"));
		expect(() => render(<CloudUsageLimitHandoffSync />)).not.toThrow();
	});
});
