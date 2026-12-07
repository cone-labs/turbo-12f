"use client";

import { useState, type ComponentProps } from "react";
import { Popover as PopoverPrimitive } from "@base-ui/react/popover";

import { useOverlayDismiss } from "@/lib/overlays";
import { cn } from "@/lib/utils";

function Popover<Payload = unknown>({
	open,
	defaultOpen,
	onOpenChange,
	...props
}: PopoverPrimitive.Root.Props<Payload>) {
	const controlled = open !== undefined;
	const [innerOpen, setInnerOpen] = useState(Boolean(defaultOpen));
	const isOpen = controlled ? open : innerOpen;
	const handleOpenChange: PopoverPrimitive.Root.Props<Payload>["onOpenChange"] = (next, details) => {
		if (!controlled) setInnerOpen(next);
		onOpenChange?.(next, details);
	};
	useOverlayDismiss(undefined, () => {
		if (!isOpen) return;
		if (!controlled) setInnerOpen(false);
		(onOpenChange as ((next: boolean) => void) | undefined)?.(false);
	});
	return <PopoverPrimitive.Root data-slot="popover" open={isOpen} onOpenChange={handleOpenChange} {...props} />;
}

function PopoverTrigger<Payload = unknown>(props: PopoverPrimitive.Trigger.Props<Payload>) {
	return <PopoverPrimitive.Trigger data-slot="popover-trigger" {...props} />;
}

function PopoverContent({
	className = "",
	positionerClassName = "",
	align = "center",
	alignOffset = 0,
	side = "bottom",
	sideOffset = 4,
	collisionAvoidance,
	sticky,
	anchor,
	...props
}: Omit<ComponentProps<typeof PopoverPrimitive.Popup>, "className"> &
	Pick<
		ComponentProps<typeof PopoverPrimitive.Positioner>,
		"align" | "alignOffset" | "side" | "sideOffset" | "collisionAvoidance" | "sticky" | "anchor"
	> & {
		className?: string;
		positionerClassName?: string;
	}) {
	return (
		<PopoverPrimitive.Portal>
			<PopoverPrimitive.Positioner
				align={align}
				alignOffset={alignOffset}
				side={side}
				sideOffset={sideOffset}
				collisionAvoidance={collisionAvoidance}
				sticky={sticky}
				anchor={anchor}
				className={cn("isolate z-50", positionerClassName)}
			>
				<PopoverPrimitive.Popup
					data-slot="popover-content"
					className={cn(
						"transition-[opacity,scale] duration-(--motion-duration-popover) ease-(--motion-ease-out) data-starting-style:opacity-0 data-starting-style:scale-95 data-ending-style:opacity-0 data-ending-style:scale-95 bg-popover text-popover-foreground ring-foreground/10 flex flex-col gap-4 rounded-lg p-2.5 text-xs shadow-md ring-1 z-50 w-72 max-h-(--available-height) overflow-y-auto overscroll-contain origin-(--transform-origin) outline-hidden",
						className,
					)}
					{...props}
				/>
			</PopoverPrimitive.Positioner>
		</PopoverPrimitive.Portal>
	);
}

function PopoverHeader({ className = "", ...props }: ComponentProps<"div">) {
	return (
		<div
			data-slot="popover-header"
			className={cn("flex flex-col gap-1 text-xs", className)}
			{...props}
		/>
	);
}

function PopoverTitle({
	className = "",
	...props
}: Omit<ComponentProps<typeof PopoverPrimitive.Title>, "className"> & {
	className?: string;
}) {
	return (
		<PopoverPrimitive.Title
			data-slot="popover-title"
			className={cn("text-sm font-medium", className)}
			{...props}
		/>
	);
}

function PopoverDescription({
	className = "",
	...props
}: Omit<ComponentProps<typeof PopoverPrimitive.Description>, "className"> & {
	className?: string;
}) {
	return (
		<PopoverPrimitive.Description
			data-slot="popover-description"
			className={cn("text-muted-foreground", className)}
			{...props}
		/>
	);
}

Popover.displayName = "Popover";
PopoverContent.displayName = "PopoverContent";
PopoverDescription.displayName = "PopoverDescription";
PopoverHeader.displayName = "PopoverHeader";
PopoverTitle.displayName = "PopoverTitle";
PopoverTrigger.displayName = "PopoverTrigger";

export { Popover, PopoverContent, PopoverDescription, PopoverHeader, PopoverTitle, PopoverTrigger };
