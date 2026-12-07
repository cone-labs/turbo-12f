import type * as React from "react";
import { inputVariants } from "@/components/cone-labs/input";
import type { InputVariantProps } from "@/components/cone-labs/input";
import { cn } from "@/lib/utils";

export interface TextareaProps extends React.ComponentProps<"textarea"> {
	variant?: InputVariantProps["variant"];
}

function Textarea({ className = "", variant, ...props }: TextareaProps) {
	return (
		<textarea
			data-slot="textarea"
			className={cn(
				"border-input bg-background dark:bg-input/30 focus-visible:border-ring aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive dark:aria-invalid:border-destructive/50 resize-none rounded-md border px-2 py-2 transition-colors aria-invalid:ring-[2px] placeholder:text-muted-foreground flex field-sizing-content min-h-16 w-full outline-none disabled:opacity-50",
				inputVariants({ variant }),
				// Last: 16px on small screens keeps iOS from zooming on focus.
				"text-base md:text-sm/relaxed",
				className,
			)}
			{...props}
		/>
	);
}

Textarea.displayName = "Textarea";

export { Textarea };
