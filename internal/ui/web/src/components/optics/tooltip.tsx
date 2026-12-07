"use client";

import * as React from "react";
import { Tooltip as TooltipPrimitive } from "@base-ui/react/tooltip";
import type { VariantProps } from "class-variance-authority";

import { cn } from "@/lib/utils";
import { buttonVariants } from "@/components/optics/button";

export const TOOLTIP_DELAY = 150;

type TooltipInstanceContextValue = {
	isPointerOverTriggerRef: React.RefObject<boolean>;
	isPointerOverContentRef: React.RefObject<boolean>;
	openTooltip: () => void;
};

const TooltipInstanceContext = React.createContext<TooltipInstanceContextValue>({
	isPointerOverTriggerRef: { current: false },
	isPointerOverContentRef: { current: false },
	openTooltip: () => {},
});

function TooltipProvider({ children }: { children?: React.ReactNode }) {
	return <TooltipPrimitive.Provider delay={TOOLTIP_DELAY}>{children}</TooltipPrimitive.Provider>;
}

export type TooltipProps = Omit<
	React.ComponentProps<typeof TooltipPrimitive.Root>,
	"onOpenChange"
> & {
	onOpenChange?: (open: boolean, eventDetails?: TooltipPrimitive.Root.ChangeEventDetails) => void;
};

function Tooltip({ open: controlledOpen, onOpenChange, ...props }: TooltipProps) {
	const [uncontrolledOpen, setUncontrolledOpen] = React.useState(false);

	const isControlled = controlledOpen !== undefined;
	const isOpen = isControlled ? controlledOpen : uncontrolledOpen;

	const isPointerOverTriggerRef = React.useRef(false);
	const isPointerOverContentRef = React.useRef(false);

	const openTooltip = React.useCallback(() => {
		if (isControlled) {
			onOpenChange?.(true);
		} else {
			setUncontrolledOpen(true);
		}
	}, [isControlled, onOpenChange]);

	function handleOpenChange(
		nextOpen: boolean,
		eventDetails: TooltipPrimitive.Root.ChangeEventDetails,
	) {
		const dismissed =
			eventDetails.reason === "trigger-press" ||
			eventDetails.reason === "escape-key" ||
			eventDetails.reason === "outside-press";
		// Only a pointer still resting on the trigger or the tooltip holds it open; a focus-opened tooltip closes on blur.
		if (!nextOpen && !dismissed) {
			if (isPointerOverTriggerRef.current || isPointerOverContentRef.current) {
				if (isControlled) {
					onOpenChange?.(true, eventDetails);
				} else {
					setUncontrolledOpen(true);
				}
				return;
			}
		}

		if (!isControlled) {
			setUncontrolledOpen(nextOpen);
		}

		onOpenChange?.(nextOpen, eventDetails);
	}

	return (
		<TooltipInstanceContext.Provider
			value={{
				isPointerOverTriggerRef,
				isPointerOverContentRef,
				openTooltip,
			}}
		>
			<TooltipPrimitive.Root open={isOpen} onOpenChange={handleOpenChange} {...props} />
		</TooltipInstanceContext.Provider>
	);
}

export type TooltipTriggerProps = React.ComponentProps<typeof TooltipPrimitive.Trigger>;

function TooltipTrigger({
	onClick,
	onPointerDown,
	onPointerLeave,
	onPointerEnter,
	onTouchStart,
	onTouchEnd,
	onTouchCancel,
	...props
}: TooltipTriggerProps) {
	const { isPointerOverTriggerRef, isPointerOverContentRef, openTooltip } =
		React.useContext(TooltipInstanceContext);

	const longPressTimeoutRef = React.useRef<ReturnType<typeof setTimeout> | null>(null);
	const isTouchActiveRef = React.useRef(false);

	React.useEffect(() => {
		return () => {
			if (longPressTimeoutRef.current) {
				clearTimeout(longPressTimeoutRef.current);
			}
		};
	}, []);

	const handleClick = React.useCallback<NonNullable<TooltipTriggerProps["onClick"]>>(
		(event) => {
			event.stopPropagation();
			onClick?.(event);
		},
		[onClick],
	);

	const handlePointerDown = React.useCallback<NonNullable<TooltipTriggerProps["onPointerDown"]>>(
		(event) => {
			isPointerOverTriggerRef.current = true;
			event.stopPropagation();
			onPointerDown?.(event);
		},
		[onPointerDown, isPointerOverTriggerRef],
	);

	const handlePointerEnter = React.useCallback<NonNullable<TooltipTriggerProps["onPointerEnter"]>>(
		(event) => {
			isPointerOverTriggerRef.current = true;
			onPointerEnter?.(event);
		},
		[onPointerEnter, isPointerOverTriggerRef],
	);

	const handlePointerLeave = React.useCallback<NonNullable<TooltipTriggerProps["onPointerLeave"]>>(
		(event) => {
			isPointerOverTriggerRef.current = false;
			onPointerLeave?.(event);
		},
		[onPointerLeave, isPointerOverTriggerRef],
	);

	const handleTouchStart = React.useCallback<NonNullable<TooltipTriggerProps["onTouchStart"]>>(
		(event) => {
			isTouchActiveRef.current = true;
			if (longPressTimeoutRef.current) {
				clearTimeout(longPressTimeoutRef.current);
			}

			longPressTimeoutRef.current = setTimeout(() => {
				if (isTouchActiveRef.current) {
					isPointerOverTriggerRef.current = true;
					openTooltip();
					if (event.cancelable) event.preventDefault();
				}
			}, TOOLTIP_DELAY);

			onTouchStart?.(event);
		},
		[onTouchStart, isPointerOverTriggerRef, openTooltip],
	);

	const handleTouchEnd = React.useCallback<NonNullable<TooltipTriggerProps["onTouchEnd"]>>(
		(event) => {
			isTouchActiveRef.current = false;
			if (longPressTimeoutRef.current) {
				clearTimeout(longPressTimeoutRef.current);
				longPressTimeoutRef.current = null;
			}
			onTouchEnd?.(event);
		},
		[onTouchEnd],
	);

	const handleTouchCancel = React.useCallback<NonNullable<TooltipTriggerProps["onTouchCancel"]>>(
		(event) => {
			isTouchActiveRef.current = false;
			if (longPressTimeoutRef.current) {
				clearTimeout(longPressTimeoutRef.current);
				longPressTimeoutRef.current = null;
			}
			onTouchCancel?.(event);
		},
		[onTouchCancel],
	);

	return (
		<TooltipPrimitive.Trigger
			data-slot="tooltip-trigger"
			onClick={handleClick}
			onPointerDown={handlePointerDown}
			onPointerEnter={handlePointerEnter}
			onPointerLeave={handlePointerLeave}
			onTouchStart={handleTouchStart}
			onTouchEnd={handleTouchEnd}
			onTouchCancel={handleTouchCancel}
			{...props}
		/>
	);
}

export type TooltipContentProps = Omit<
	React.ComponentProps<typeof TooltipPrimitive.Popup>,
	"className"
> &
	Pick<
		React.ComponentProps<typeof TooltipPrimitive.Positioner>,
		"align" | "alignOffset" | "side" | "sideOffset"
	> & {
		className?: string;
		variant?: VariantProps<typeof buttonVariants>["variant"];
	};

function TooltipContent({
	className = "",
	side = "top",
	sideOffset = 4,
	align = "center",
	alignOffset = 0,
	variant = "raised",
	children = null,
	onPointerEnter,
	onPointerLeave,
	...props
}: TooltipContentProps) {
	const { isPointerOverContentRef } = React.useContext(TooltipInstanceContext);

	const handlePointerEnter = React.useCallback<NonNullable<TooltipContentProps["onPointerEnter"]>>(
		(event) => {
			isPointerOverContentRef.current = true;
			onPointerEnter?.(event);
		},
		[onPointerEnter, isPointerOverContentRef],
	);

	const handlePointerLeave = React.useCallback<NonNullable<TooltipContentProps["onPointerLeave"]>>(
		(event) => {
			isPointerOverContentRef.current = false;
			onPointerLeave?.(event);
		},
		[onPointerLeave, isPointerOverContentRef],
	);

	return (
		<TooltipPrimitive.Portal>
			<TooltipPrimitive.Positioner
				align={align}
				alignOffset={alignOffset}
				side={side}
				sideOffset={sideOffset}
				className="isolate z-50"
			>
				<TooltipPrimitive.Popup
					data-slot="tooltip-content"
					className={cn(
						"rounded-md px-3 py-1.5 text-xs **:data-[slot=kbd]:rounded-md bg-background text-foreground dark:bg-sidebar z-50 w-fit",
						buttonVariants({ variant, size: "default", animation: "none" }),
						"transition-opacity duration-(--motion-duration-tooltip) ease-(--motion-ease-out) data-starting-style:opacity-0 data-ending-style:opacity-0 data-instant:transition-none",
						"h-auto max-w-[min(20rem,calc(100vw-1.5rem))] text-start whitespace-normal [overflow-wrap:anywhere]",
						className,
					)}
					onPointerEnter={handlePointerEnter}
					onPointerLeave={handlePointerLeave}
					{...props}
				>
					{/* Scroll inside so the arrow, which sits outside the box, isn't clipped. */}
					<div className="flex max-h-[min(24rem,calc(100dvh-2rem))] flex-col gap-2 overflow-y-auto overscroll-contain">
						{children}
					</div>

					<TooltipPrimitive.Arrow className="size-2.5 translate-y-[calc(-50%_-_2px)] rotate-45 rounded-[2px] bg-background fill-background dark:bg-sidebar dark:fill-sidebar z-40 data-[side=bottom]:top-1 data-[side=left]:top-1/2! data-[side=left]:-right-1 data-[side=left]:-translate-y-1/2 data-[side=right]:top-1/2! data-[side=right]:-left-1 data-[side=right]:-translate-y-1/2 data-[side=top]:-bottom-2.5" />
				</TooltipPrimitive.Popup>
			</TooltipPrimitive.Positioner>
		</TooltipPrimitive.Portal>
	);
}

function Tip({
	label,
	side,
	children,
}: {
	label: React.ReactNode;
	side?: TooltipContentProps["side"];
	children: React.ReactElement<{ children?: React.ReactNode }>;
}) {
	if (!label) return children;
	const inner = children.props.children;
	return (
		<Tooltip>
			<TooltipTrigger render={children} {...(inner === undefined ? {} : { children: inner })} />
			<TooltipContent side={side}>{label}</TooltipContent>
		</Tooltip>
	);
}

Tooltip.displayName = "Tooltip";
TooltipTrigger.displayName = "TooltipTrigger";
TooltipContent.displayName = "TooltipContent";
TooltipProvider.displayName = "TooltipProvider";

export { Tooltip, TooltipTrigger, TooltipContent, TooltipProvider, Tip };
