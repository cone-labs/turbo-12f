"use client";

import type * as React from "react";
import { Toggle as TogglePrimitive } from "@base-ui/react/toggle";
import { cva } from "class-variance-authority";
import type { VariantProps } from "class-variance-authority";

import { cn } from "@/lib/utils";

const toggleVariants = cva(
	// Pressed inverts to foreground (Base UI sets `data-pressed`), so it reads apart from hover's muted fill.
	// Press feedback matches Button: 0.97 over the press duration and ease, skipped under reduced motion.
	"not-data-pressed:hover:text-foreground not-data-pressed:hover:bg-muted data-pressed:bg-foreground data-pressed:text-background data-pressed:hover:bg-foreground/90 focus-visible:border-ring aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive gap-1 rounded-md text-xs font-medium transition-[color,background-color,border-color,box-shadow,scale] duration-(--motion-duration-press) ease-(--motion-ease-out) motion-safe:active:scale-[0.97] [&_svg:not([class*='size-'])]:size-3.5 group/toggle inline-flex items-center justify-center whitespace-nowrap outline-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0",
	{
		variants: {
			variant: {
				default: "bg-transparent",
				outline: "border-input data-pressed:border-foreground border bg-transparent",
			},
			size: {
				default: "min-h-7 min-w-7 px-2 py-1",
				sm: "min-h-6 min-w-6 rounded-[min(var(--radius-md),8px)] px-1.5 py-0.5 text-xs [&_svg:not([class*='size-'])]:size-3",
				lg: "min-h-8 min-w-8 px-2 py-1",
			},
		},
		defaultVariants: {
			variant: "default",
			size: "default",
		},
	},
);

export type ToggleProps = Omit<React.ComponentProps<typeof TogglePrimitive>, "className"> &
	VariantProps<typeof toggleVariants> & {
		className?: string;
	};

function Toggle({ className = "", variant = "default", size = "default", ...props }: ToggleProps) {
	return (
		<TogglePrimitive
			data-slot="toggle"
			className={cn(toggleVariants({ variant, size, className }))}
			{...props}
		/>
	);
}

Toggle.displayName = "Toggle";

export { Toggle, toggleVariants };
