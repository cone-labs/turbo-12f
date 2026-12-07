"use client";

import * as React from "react";
import { Tabs as BaseTabs } from "@base-ui/react/tabs";

import { cn } from "@/lib/utils";

// Vendored from v0.2.0, where the tab highlight moves instantly (`duration: 0`) and panels switch
// without a cross-fade. An indicator that never animates is the selected tab's own fill, so the
// factory styles the active tab (Base UI sets `data-active`) instead of shipping upstream's
// motion-driven Highlight helper. Panels render as plain Base UI panels for the same reason.

type TabsListVariant = "default" | "outline" | "underline";

const TabsVariantContext = React.createContext<TabsListVariant>("default");

export type TabsProps = Omit<
	React.ComponentProps<typeof BaseTabs.Root>,
	"className" | "value" | "defaultValue" | "onValueChange"
> & {
	className?: string;
	value?: string;
	defaultValue?: string;
	onValueChange?: (value: string, eventDetails: BaseTabs.Root.ChangeEventDetails) => void;
};

function Tabs({ className = "", ...props }: TabsProps) {
	return <BaseTabs.Root data-slot="tabs" className={cn("flex flex-col gap-2", className)} {...props} />;
}

export type TabsListProps = Omit<React.ComponentProps<typeof BaseTabs.List>, "className"> & {
	className?: string;
	variant?: TabsListVariant;
};

const listStyles: Record<TabsListVariant, string> = {
	default:
		"bg-muted text-muted-foreground inline-flex h-9 w-fit items-center justify-center rounded-lg p-[3px]",
	outline:
		"bg-muted text-muted-foreground inline-flex h-9 w-fit items-center justify-center rounded-lg p-[3px]",
	underline: "inline-flex h-9 w-fit items-center justify-center gap-1 border-b border-border",
};

function TabsList({ className = "", variant = "default", ...props }: TabsListProps) {
	return (
		<TabsVariantContext.Provider value={variant}>
			<BaseTabs.List data-slot="tabs-list" className={cn(listStyles[variant], className)} {...props} />
		</TabsVariantContext.Provider>
	);
}

const tabBase =
	"data-active:text-foreground text-muted-foreground inline-flex flex-1 items-center justify-center gap-1.5 w-full text-sm font-medium whitespace-nowrap transition-[color,background-color,border-color,box-shadow] duration-(--motion-duration-press) ease-(--motion-ease-out) disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4";

const tabStyles: Record<TabsListVariant, string> = {
	default: cn(
		tabBase,
		"h-[calc(100%-1px)] rounded-md border border-transparent px-2 py-1 focus-visible:border-ring data-active:border-input data-active:bg-background dark:data-active:bg-input/30 data-active:shadow-sm",
	),
	outline: cn(
		tabBase,
		"h-[calc(100%-1px)] rounded-md border border-transparent px-2 py-1 focus-visible:border-ring data-active:border-input dark:data-active:bg-input/30",
	),
	underline: cn(
		tabBase,
		"relative h-full px-3 py-2 after:absolute after:inset-x-0 after:-bottom-px after:h-0.5 data-active:after:bg-foreground",
	),
};

export type TabsTabProps = Omit<React.ComponentProps<typeof BaseTabs.Tab>, "className" | "value"> & {
	className?: string;
	value?: string;
};

function TabsTab({ className = "", value = "", ...props }: TabsTabProps) {
	const variant = React.useContext(TabsVariantContext);

	return (
		<BaseTabs.Tab
			data-slot="tabs-tab"
			value={value}
			className={cn(tabStyles[variant], className)}
			{...props}
		/>
	);
}

export type TabsPanelsProps = React.ComponentProps<"div">;

// The container takes each panel's height at once instead of animating to it.
function TabsPanels({ className = "", ...props }: TabsPanelsProps) {
	return <div data-slot="tabs-panels" className={className} {...props} />;
}

export type TabsPanelProps = Omit<
	React.ComponentProps<typeof BaseTabs.Panel>,
	"className" | "value"
> & {
	className?: string;
	value?: string;
};

// Panels switch at once: tabs are used too often for a cross-fade to read as anything but delay.
function TabsPanel({ className = "", value = "", keepMounted = false, ...props }: TabsPanelProps) {
	return (
		<BaseTabs.Panel
			data-slot="tabs-panel"
			value={value}
			keepMounted={keepMounted}
			className={cn("flex-1 outline-none", className)}
			{...props}
		/>
	);
}

const TabsTrigger = TabsTab;
const TabsContents = TabsPanels;
const TabsContent = TabsPanel;

Tabs.displayName = "Tabs";
TabsList.displayName = "TabsList";
TabsTab.displayName = "TabsTab";
TabsPanels.displayName = "TabsPanels";
TabsPanel.displayName = "TabsPanel";

export { Tabs, TabsList, TabsTab, TabsTrigger, TabsPanels, TabsContents, TabsPanel, TabsContent };
