"use client";

import type * as React from "react";
import { Collapsible as CollapsiblePrimitive } from "@base-ui/react/collapsible";
import { cn } from "@/lib/utils";

function Collapsible(props: React.ComponentProps<typeof CollapsiblePrimitive.Root>) {
	// Pass `open` through untouched: a default would make the root controlled and it would never open.
	return <CollapsiblePrimitive.Root data-slot="collapsible" {...props} />;
}

function CollapsibleTrigger({
	disabled = false,
	className = "",
	...props
}: React.ComponentProps<typeof CollapsiblePrimitive.Trigger>) {
	return (
		<CollapsiblePrimitive.Trigger
			data-slot="collapsible-trigger"
			disabled={disabled}
			className={className}
			{...props}
		/>
	);
}

function CollapsibleContent({
	className = "",
	forceMount = false,
	children = null,
	...props
}: Omit<React.ComponentProps<typeof CollapsiblePrimitive.Panel>, "className"> & {
	className?: string;
	forceMount?: boolean;
}) {
	return (
		<CollapsiblePrimitive.Panel
			data-slot="collapsible-content"
			keepMounted={forceMount}
			className={cn(
				"grid motion-safe:transition-[grid-template-rows,opacity] motion-reduce:transition-opacity duration-(--motion-duration-panel) ease-(--motion-ease-out) data-[ending-style]:duration-(--motion-duration-popover)",
				"data-[closed]:grid-rows-[0fr] data-[closed]:opacity-0",
				"data-[starting-style]:grid-rows-[0fr] data-[ending-style]:grid-rows-[0fr]",
				"data-[open]:grid-rows-[1fr] data-[open]:opacity-100",
			)}
			{...props}
		>
			{/* Negative margin widens the clip box so focus outlines are not cut off. */}
			<div className={cn("-mx-1 min-h-0 overflow-hidden px-1", className)}>{children}</div>
		</CollapsiblePrimitive.Panel>
	);
}

Collapsible.displayName = "Collapsible";
CollapsibleTrigger.displayName = "CollapsibleTrigger";
CollapsibleContent.displayName = "CollapsibleContent";

export { Collapsible, CollapsibleTrigger, CollapsibleContent };
