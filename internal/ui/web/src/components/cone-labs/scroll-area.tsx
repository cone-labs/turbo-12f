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
			start: false,
			end: false,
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
				start: Math.abs(scrollLeft) > 0,
				end: Math.abs(scrollLeft) + clientWidth < scrollWidth - 1,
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
					role={ariaLabel || ariaLabelledby ? "region" : undefined}
					aria-label={ariaLabel}
					aria-labelledby={ariaLabelledby}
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
		start: boolean;
		end: boolean;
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
							className="absolute inset-x-0 top-0 transition-[height,opacity] spring-effects-default"
							style={{
								height: showMask.top ? `${maskHeight}px` : "0px",
								opacity: showMask.top ? 1 : 0,
								backgroundImage: `linear-gradient(to bottom, ${colorVar}, transparent)`,
							}}
						/>
						<div
							className="absolute inset-x-0 bottom-0 transition-[height,opacity] spring-effects-default"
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
								"absolute inset-x-0 top-0 transition-[height,opacity] spring-effects-default before:from-background before:bg-gradient-to-b before:to-transparent",
								"before:absolute before:inset-x-0 before:top-0 before:h-full before:content-['']",
								showMask.top ? "before:opacity-100" : "before:opacity-0",
							)}
							style={{
								height: showMask.top ? `${maskHeight}px` : "0px",
							}}
						/>
						<div
							className={cn(
								"absolute inset-x-0 bottom-0 transition-[height,opacity] spring-effects-default after:from-background after:bg-gradient-to-t after:to-transparent",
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
							className="absolute inset-y-0 inset-s-0 transition-[width,opacity] spring-effects-default"
							style={{
								width: showMask.start ? `${maskHeight}px` : "0px",
								opacity: showMask.start ? 1 : 0,
								backgroundImage: `linear-gradient(to ${showMask.rtl ? "left" : "right"}, ${colorVar}, transparent)`,
							}}
						/>
						<div
							className="absolute inset-y-0 inset-e-0 transition-[width,opacity] spring-effects-default"
							style={{
								width: showMask.end ? `${maskHeight}px` : "0px",
								opacity: showMask.end ? 1 : 0,
								backgroundImage: `linear-gradient(to ${showMask.rtl ? "right" : "left"}, ${colorVar}, transparent)`,
							}}
						/>
					</>
				) : (
					<>
						<div
							className={cn(
								"absolute inset-y-0 inset-s-0 transition-[width,opacity] spring-effects-default before:from-background before:bg-gradient-to-r rtl:before:bg-gradient-to-l before:to-transparent",
								"before:absolute before:inset-y-0 before:inset-s-0 before:w-full before:content-['']",
								showMask.start ? "before:opacity-100" : "before:opacity-0",
							)}
							style={{
								width: showMask.start ? `${maskHeight}px` : "0px",
							}}
						/>
						<div
							className={cn(
								"absolute inset-y-0 inset-e-0 transition-[width,opacity] spring-effects-default after:from-background after:bg-gradient-to-l rtl:after:bg-gradient-to-r after:to-transparent",
								"after:absolute after:inset-y-0 after:inset-e-0 after:w-full after:content-['']",
								showMask.end ? "after:opacity-100" : "after:opacity-0",
							)}
							style={{
								width: showMask.end ? `${maskHeight}px` : "0px",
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
