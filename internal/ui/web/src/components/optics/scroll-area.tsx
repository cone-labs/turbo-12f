"use client";

import * as React from "react";

import { cn } from "@/lib/utils";

interface ScrollAreaProps extends React.ComponentPropsWithoutRef<"div"> {
	scrollHideDelay?: number;
	viewportClassName?: string;
	maskClassName?: string;
	maskHeight?: number;
	maskColor?: string;
}

const ScrollArea = React.forwardRef<HTMLDivElement, ScrollAreaProps>(
	(
		{
			className = "",
			children = null,
			scrollHideDelay: _scrollHideDelay = 0,
			viewportClassName = "",
			maskClassName = "",
			maskHeight = 30,
			maskColor = undefined,
			"aria-label": ariaLabel,
			"aria-labelledby": ariaLabelledby,
			...props
		},
		ref,
	) => {
		const [showMask, setShowMask] = React.useState({
			top: false,
			bottom: false,
			left: false,
			right: false,
			rtl: false,
		});
		const viewportRef = React.useRef<HTMLDivElement>(null);

		const checkScrollability = React.useCallback(() => {
			const element = viewportRef.current;
			if (!element) {
				return;
			}

			const { scrollTop, scrollLeft, scrollWidth, clientWidth, scrollHeight, clientHeight } =
				element;
			setShowMask((prev) => ({
				...prev,
				top: scrollTop > 0,
				bottom: scrollTop + clientHeight < scrollHeight - 1,
				// RTL scrollLeft runs from 0 down to negative, so measure from the inline start.
				left: Math.abs(scrollLeft) > 0,
				right: Math.abs(scrollLeft) + clientWidth < scrollWidth - 1,
				rtl: getComputedStyle(element).direction === "rtl",
			}));
		}, []);

		React.useEffect(() => {
			if (typeof window === "undefined") {
				return;
			}

			const element = viewportRef.current;
			if (!element) {
				return;
			}

			const controller = new AbortController();
			const { signal } = controller;

			const resizeObserver = new ResizeObserver(checkScrollability);
			resizeObserver.observe(element);

			element.addEventListener("scroll", checkScrollability, { signal });
			window.addEventListener("resize", checkScrollability, { signal });

			checkScrollability();

			return () => {
				controller.abort();
				resizeObserver.disconnect();
			};
		}, [checkScrollability]);

		return (
			<div
				ref={ref}
				data-slot="scroll-area"
				className={cn("relative overflow-hidden", className)}
				{...props}
			>
				<div
					ref={viewportRef}
					data-slot="scroll-area-viewport"
					// The focusable viewport is the named landmark when the consumer labels it.
					role={ariaLabel || ariaLabelledby ? "region" : undefined}
					aria-label={ariaLabel}
					aria-labelledby={ariaLabelledby}
					// The viewport fills an overflow-hidden root, so an outside ring would be clipped.
					data-focus-inset
					className={cn(
						"size-full overflow-auto rounded-[inherit] scrollbar-thin scrollbar-track-transparent",
						viewportClassName,
					)}
					tabIndex={0}
				>
					{children}
				</div>

				{maskHeight > 0 && (
					<ScrollMask
						showMask={showMask}
						className={maskClassName}
						maskHeight={maskHeight}
						maskColor={maskColor}
					/>
				)}
			</div>
		);
	},
);

ScrollArea.displayName = "ScrollArea";

interface ScrollBarProps extends React.ComponentProps<"div"> {
	orientation?: "vertical" | "horizontal";
}

function ScrollBar(_props: ScrollBarProps) {
	return null;
}

interface ScrollMaskProps extends React.ComponentProps<"div"> {
	showMask: {
		top: boolean;
		bottom: boolean;
		/** Inline start, despite the name. */
		left: boolean;
		/** Inline end, despite the name. */
		right: boolean;
		rtl: boolean;
	};
	maskHeight: number;
	maskColor?: string;
}

const ScrollMask = ({
	showMask,
	maskHeight,
	maskColor = undefined,
	className = "",
	...props
}: ScrollMaskProps) => {
	const getColorVar = () => {
		if (!maskColor || maskColor === "from-background") {
			return null;
		}
		const colorName = maskColor.startsWith("from-") ? maskColor.slice(5) : maskColor;
		return `var(--${colorName})`;
	};

	const colorVar = getColorVar();
	const useCustomColor = colorVar !== null;

	return (
		<>
			<div
				{...props}
				aria-hidden="true"
				className={cn("pointer-events-none absolute inset-0 z-10", className)}
			>
				{useCustomColor ? (
					<>
						<div
							className="absolute inset-x-0 top-0 transition-[height,opacity] duration-(--motion-duration-panel) ease-(--motion-ease-out)"
							style={{
								height: showMask.top ? `${maskHeight}px` : "0px",
								opacity: showMask.top ? 1 : 0,
								backgroundImage: `linear-gradient(to bottom, ${colorVar}, transparent)`,
							}}
						/>
						<div
							className="absolute inset-x-0 bottom-0 transition-[height,opacity] duration-(--motion-duration-panel) ease-(--motion-ease-out)"
							style={{
								height: showMask.bottom ? `${maskHeight}px` : "0px",
								opacity: showMask.bottom ? 1 : 0,
								backgroundImage: `linear-gradient(to top, ${colorVar}, transparent)`,
							}}
						/>
					</>
				) : (
					<>
						<div
							className={cn(
								"absolute inset-x-0 top-0 transition-[height,opacity] duration-(--motion-duration-panel) ease-(--motion-ease-out) before:from-background before:bg-gradient-to-b before:to-transparent",
								"before:absolute before:inset-x-0 before:top-0 before:h-full before:content-['']",
								showMask.top ? "before:opacity-100" : "before:opacity-0",
							)}
							style={{
								height: showMask.top ? `${maskHeight}px` : "0px",
							}}
						/>
						<div
							className={cn(
								"absolute inset-x-0 bottom-0 transition-[height,opacity] duration-(--motion-duration-panel) ease-(--motion-ease-out) after:from-background after:bg-gradient-to-t after:to-transparent",
								"after:absolute after:inset-x-0 after:bottom-0 after:h-full after:content-['']",
								showMask.bottom ? "after:opacity-100" : "after:opacity-0",
							)}
							style={{
								height: showMask.bottom ? `${maskHeight}px` : "0px",
							}}
						/>
					</>
				)}
			</div>
			<div
				{...props}
				aria-hidden="true"
				className={cn("pointer-events-none absolute inset-0 z-10", className)}
			>
				{useCustomColor ? (
					<>
						<div
							className="absolute inset-y-0 inset-s-0 transition-[width,opacity] duration-(--motion-duration-panel) ease-(--motion-ease-out)"
							style={{
								width: showMask.left ? `${maskHeight}px` : "0px",
								opacity: showMask.left ? 1 : 0,
								backgroundImage: `linear-gradient(to ${showMask.rtl ? "left" : "right"}, ${colorVar}, transparent)`,
							}}
						/>
						<div
							className="absolute inset-y-0 inset-e-0 transition-[width,opacity] duration-(--motion-duration-panel) ease-(--motion-ease-out)"
							style={{
								width: showMask.right ? `${maskHeight}px` : "0px",
								opacity: showMask.right ? 1 : 0,
								backgroundImage: `linear-gradient(to ${showMask.rtl ? "right" : "left"}, ${colorVar}, transparent)`,
							}}
						/>
					</>
				) : (
					<>
						<div
							className={cn(
								"absolute inset-y-0 inset-s-0 transition-[width,opacity] duration-(--motion-duration-panel) ease-(--motion-ease-out) before:from-background before:bg-gradient-to-r rtl:before:bg-gradient-to-l before:to-transparent",
								"before:absolute before:inset-y-0 before:inset-s-0 before:w-full before:content-['']",
								showMask.left ? "before:opacity-100" : "before:opacity-0",
							)}
							style={{
								width: showMask.left ? `${maskHeight}px` : "0px",
							}}
						/>
						<div
							className={cn(
								"absolute inset-y-0 inset-e-0 transition-[width,opacity] duration-(--motion-duration-panel) ease-(--motion-ease-out) after:from-background after:bg-gradient-to-l rtl:after:bg-gradient-to-r after:to-transparent",
								"after:absolute after:inset-y-0 after:inset-e-0 after:w-full after:content-['']",
								showMask.right ? "after:opacity-100" : "after:opacity-0",
							)}
							style={{
								width: showMask.right ? `${maskHeight}px` : "0px",
							}}
						/>
					</>
				)}
			</div>
		</>
	);
};

ScrollBar.displayName = "ScrollBar";

export { ScrollArea, ScrollBar };
