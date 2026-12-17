import "./styles.css";
import { createRoot } from "react-dom/client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import "./i18n";
import { UsageLimits } from "./components/usage/UsageLimits";
import { TooltipProvider } from "./components/ui/tooltip";
import type { AgentAccount } from "./hooks/useAgentAccounts";
const now = new Date();
const iso = (h: number) => new Date(now.getTime() + h * 3600_000).toISOString();
const fetchedAt = new Date(now.getTime() - 60_000).toISOString();
const acc = (id: string, provider: any, email: string, def: boolean, windows: any[]): AgentAccount => ({ id, provider, device: def, email, plan: "Max", kind: "subscription", default: def, signedIn: true, loggedIn: true, limits: { fetchedAt, windows } } as any);
const accounts = [
	acc("c1", "claude", "work@example.com", true, [
		{ id: "five_hour", label: "Session (5h)", usedPercent: 38, durationMinutes: 300, resetsAt: iso(2.5) },
		{ id: "w", label: "Weekly", usedPercent: 86, durationMinutes: 10080, resetsAt: iso(80) },
		{ id: "wo", label: "Weekly · Opus", usedPercent: 12, durationMinutes: 10080, resetsAt: iso(80) },
		{ id: "model:Fable", label: "Weekly · Fable", usedPercent: 41, durationMinutes: 10080, resetsAt: iso(80) },
	]),
	acc("c2", "claude", "side@example.com", false, [
		{ id: "five_hour", label: "Session (5h)", usedPercent: 100, durationMinutes: 300, resetsAt: iso(1) },
		{ id: "w", label: "Weekly", usedPercent: 55, durationMinutes: 10080, resetsAt: iso(100) },
	]),
	acc("c3", "claude", "team@example.com", false, [
		{ id: "five_hour", label: "Session (5h)", usedPercent: 20, durationMinutes: 300, resetsAt: iso(3.7) },
		{ id: "w", label: "Weekly", usedPercent: 31, durationMinutes: 10080, resetsAt: iso(122) },
		{ id: "model:Fable", label: "Weekly · Fable", usedPercent: 9, durationMinutes: 10080, resetsAt: iso(122) },
	]),
	acc("x2", "codex", "codex-2@example.com", false, [
		{ id: "five_hour", label: "Session (5h)", usedPercent: 64, durationMinutes: 300, resetsAt: iso(1.8) },
		{ id: "w", label: "Weekly", usedPercent: 81, durationMinutes: 10080, resetsAt: iso(51) },
	]),
	acc("x1", "codex", "codex@example.com", true, [
		{ id: "five_hour", label: "Session (5h)", usedPercent: 8, durationMinutes: 300, resetsAt: iso(4) },
		{ id: "w", label: "Weekly", usedPercent: 24, durationMinutes: 10080, resetsAt: iso(120) },
	]),
	acc("a1", "agy", "agy@example.com", true, [
		{ id: "g5", label: "Gemini · Session (5h)", usedPercent: 12, durationMinutes: 300, resetsAt: iso(3) },
		{ id: "gw", label: "Gemini · Weekly", usedPercent: 3, durationMinutes: 10080, resetsAt: iso(150) },
		{ id: "t5", label: "Claude and GPT · Session (5h)", usedPercent: 0, durationMinutes: 300 },
	]),
];
createRoot(document.getElementById("root")!).render(<QueryClientProvider client={new QueryClient()}><TooltipProvider><UsageLimits accounts={accounts} now={now} /></TooltipProvider></QueryClientProvider>);
