import { useSyncExternalStore } from "react";
import { useUiStore } from "../stores/ui-store";
import { modularSidebarEnabled } from "./modular-sidebar";

/**
 * Which tab strip the tab shortcuts (previous/next tab, close tab, reopen
 * closed tab) act on: the right sidebar's, while the person last clicked or
 * focused something inside it, else the centre pane's. Tracked from pointer
 * and focus events, so clicking a sidebar tab, or text in a sidebar panel that
 * takes no focus, both count. Only the Modular sidebar's tabs take them, and
 * only while the sidebar is open.
 */

const INSPECTOR_SELECTOR = '[data-testid="panel-inspector"]';
const OPEN_INSPECTOR_SELECTOR = '[data-testid="panel-inspector"]:not([data-state="collapsed"])';

let inInspector = false;
let centerHasClosableTab = false;
let tracking = false;
const listeners = new Set<() => void>();

function notify(): void {
	for (const listener of listeners) listener();
}

function set(next: boolean): void {
	if (next === inInspector) return;
	inInspector = next;
	notify();
}

/** A menu draws outside the strip it opened from, so a click in one changes nothing. */
const MENU_SELECTOR = '[role="menu"], [data-radix-popper-content-wrapper]';

function note(event: Event): void {
	const target = event.target;
	if (target instanceof Element && target.closest(MENU_SELECTOR) !== null) return;
	set(target instanceof Element && target.closest(INSPECTOR_SELECTOR) !== null);
}

function track(): void {
	if (tracking || typeof document === "undefined") return;
	tracking = true;
	document.addEventListener("pointerdown", note, true);
	document.addEventListener("focusin", note, true);
}

function inspectorOpenInDom(): boolean {
	return document.querySelector(OPEN_INSPECTOR_SELECTOR) !== null;
}

/** Whether the tab shortcuts should act on the right sidebar's tabs now. */
export function tabShortcutsTargetInspector(): boolean {
	track();
	return inInspector && modularSidebarEnabled(useUiStore.getState()) && inspectorOpenInDom();
}

/**
 * Whether Close tab (Cmd/Ctrl+W) should close the right sidebar (or its active
 * modular tab) instead of a centre pane tab.
 */
export function closeShortcutTargetsInspector(): boolean {
	track();
	return inspectorOpenInDom() && (inInspector || !centerHasClosableTab);
}

function subscribe(listener: () => void): () => void {
	track();
	listeners.add(listener);
	// Modular sidebar switching on or off changes the answer too.
	const unsubscribeStore = useUiStore.subscribe(listener);
	return () => {
		listeners.delete(listener);
		unsubscribeStore();
	};
}

/** `tabShortcutsTargetInspector`, re-rendering when it changes. */
export function useTabShortcutsTargetInspector(): boolean {
	return useSyncExternalStore(subscribe, tabShortcutsTargetInspector, () => false);
}

/** `closeShortcutTargetsInspector`, re-rendering when it changes. */
export function useCloseShortcutTargetsInspector(): boolean {
	return useSyncExternalStore(subscribe, closeShortcutTargetsInspector, () => false);
}

/** Reports whether the centre pane currently has a closable tab or split pane. */
export function setCenterPaneClosableTab(hasClosable: boolean): void {
	if (hasClosable === centerHasClosableTab) return;
	centerHasClosableTab = hasClosable;
	notify();
}

/** Re-evaluates subscribers after the inspector rail's DOM state commits. */
export function notifyInspectorShortcutScope(): void {
	notify();
}

/** Hands the tab shortcuts back to the centre pane, as when the sidebar closes. */
export function leaveInspectorShortcutScope(): void {
	set(false);
}
