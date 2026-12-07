"use client";

import { cn } from "@/lib/utils";
import { cva } from "class-variance-authority";
import type { VariantProps } from "class-variance-authority";
import { isValidElement } from "react";
import type { ComponentProps, ReactNode } from "react";

// Vendored without upstream's `useHotkey`/`hotkey`/`onHotkeyPress`/`animate` props: they need
// react-hotkeys-hook, which the factory does not ship. Shortcuts are bound by their owners instead.

function extractTextFromChildren(children: unknown): string {
	if (!children) {
		return "";
	}
	if (typeof children === "string") {
		return children;
	}
	if (typeof children === "number") {
		return String(children);
	}
	if (Array.isArray(children)) {
		return children
			.map((child) => extractTextFromChildren(child))
			.filter(Boolean)
			.join("");
	}
	if (isValidElement<{ children?: ReactNode }>(children)) {
		return extractTextFromChildren(children.props.children);
	}
	return "";
}

const kbdVariants = cva(
	"select-none outline-hidden transition-[color,background-color,border-color,box-shadow] duration-(--motion-duration-press) ease-(--motion-ease-out)",
	{
		variants: {
			variant: {
				default: "rounded-lg border border-border bg-card",
				legacy:
					"bg-muted text-muted-foreground pointer-events-none inline-flex h-5 w-fit min-w-5 items-center justify-center gap-1 rounded-sm px-1 font-sans text-xs font-medium [&_svg:not([class*='size-'])]:size-3 [[data-slot=tooltip-content]_&]:bg-background/20 [[data-slot=tooltip-content]_&]:text-background dark:[[data-slot=tooltip-content]_&]:bg-background/10",
			},
		},
		defaultVariants: {
			variant: "default",
		},
	},
);

const kbdInnerVariants = cva(
	"flex items-center justify-center size-full rounded-[calc(var(--radius)-1px)] transition-colors duration-(--motion-duration-press) ease-(--motion-ease-out)",
	{
		variants: {
			variant: {
				default: "bg-muted px-3 py-1 text-muted-foreground active:bg-accent",
				legacy: "",
			},
		},
		defaultVariants: {
			variant: "default",
		},
	},
);

export type KbdProps = ComponentProps<"kbd"> & VariantProps<typeof kbdVariants>;

function Kbd({ className = "", variant = "default", children = null, ...props }: KbdProps) {
	if (variant === "legacy") {
		return (
			<kbd data-slot="kbd" className={cn(kbdVariants({ variant }), className)} {...props}>
				{children}
			</kbd>
		);
	}

	const isCompound =
		extractTextFromChildren(children).includes("+") ||
		(Array.isArray(children) && children.length > 1);

	return (
		<kbd
			data-slot="kbd"
			className={cn(!isCompound && "aspect-square", kbdVariants({ variant }), className)}
			{...props}
		>
			<span className={kbdInnerVariants({ variant })}>
				<span className="block text-center align-center text-xs">{children}</span>
			</span>
		</kbd>
	);
}

function KbdGroup({ className, ...props }: ComponentProps<"kbd">) {
	return (
		<kbd
			data-slot="kbd-group"
			className={cn("inline-flex items-center gap-1", className)}
			{...props}
		/>
	);
}

Kbd.displayName = "Kbd";
KbdGroup.displayName = "KbdGroup";

export { Kbd, KbdGroup, kbdVariants };
