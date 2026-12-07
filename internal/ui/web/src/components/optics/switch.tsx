"use client";

import type * as React from "react";
import { Switch as SwitchPrimitive } from "@base-ui/react/switch";
import { cn } from "@/lib/utils";

export interface SwitchProps extends Omit<
	React.ComponentProps<typeof SwitchPrimitive.Root>,
	"className"
> {
	className?: string;
	size?: "default" | "sm";
}

function Switch({ className = "", size = "default", ...props }: SwitchProps) {
	return (
		<SwitchPrimitive.Root
			data-slot="switch"
			data-size={size}
			// A native <button> carries the id, so a sibling <Label htmlFor> names it the platform way.
			nativeButton
			render={<button type="button" />}
			className={cn(
				"data-checked:bg-primary data-unchecked:bg-input focus-visible:border-ring aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive dark:aria-invalid:border-destructive/50 dark:data-unchecked:bg-input/80 shrink-0 rounded-full squircle-none border border-transparent aria-invalid:ring-[2px] data-[size=default]:h-[16.6px] data-[size=default]:w-[28px] data-[size=sm]:h-[14px] data-[size=sm]:w-[24px] peer group/switch relative inline-flex items-center transition-colors duration-(--motion-duration-press) ease-(--motion-ease-out) outline-none after:absolute after:-inset-x-3 after:-inset-y-2 data-disabled:opacity-50",
				className,
			)}
			{...props}
		>
			<SwitchPrimitive.Thumb
				data-slot="switch-thumb"
				className={cn(
					// Light unchecked: background on the --input track (3.51:1). The slide is movement, so it is motion-safe only.
					"bg-background dark:data-unchecked:bg-foreground dark:data-checked:bg-primary-foreground rounded-full squircle-none group-data-[size=default]/switch:size-3.5 group-data-[size=sm]/switch:size-3 data-checked:translate-x-[calc(100%-2px)] rtl:data-checked:-translate-x-[calc(100%-2px)] data-unchecked:translate-x-0 pointer-events-none block ring-0 motion-safe:transition-transform motion-safe:duration-(--motion-duration-press) motion-safe:ease-(--motion-ease-out)",
					"shadow-xs",
				)}
			/>
		</SwitchPrimitive.Root>
	);
}

Switch.displayName = "Switch";

export { Switch };
