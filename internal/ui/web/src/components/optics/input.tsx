import type * as React from "react";
import { Input as InputPrimitive } from "@base-ui/react/input";
import { cva } from "class-variance-authority";
import type { VariantProps } from "class-variance-authority";
import { cn } from "@/lib/utils";

/**
 * Edge and fill for text fields (Input, Textarea, InputGroup). Fields take only these, never
 * `buttonVariants`, whose nowrap, select-none and medium weight break typing and wrapping.
 * The keys mirror `buttonVariants` so existing `variant` props keep type-checking; variants with
 * no field meaning (colour, selected, link) fall back to the default edge.
 */
const inputVariants = cva("", {
	variants: {
		variant: {
			default: "",
			outline: "",
			decorations: "",
			raised: "border-b-2 shadow-sm",
			secondary: "bg-secondary dark:bg-secondary",
			muted: "bg-muted dark:bg-muted",
			ghost: "border-transparent bg-transparent dark:bg-transparent hover:bg-accent",
			selected: "",
			info: "",
			success: "",
			warning: "",
			destructive: "",
			link: "",
		},
	},
});

export type InputVariantProps = VariantProps<typeof inputVariants>;

function Input({
	className = "",
	type = "text",
	variant,
	...props
}: Omit<React.ComponentProps<typeof InputPrimitive>, "className"> &
	InputVariantProps & {
		className?: string;
	}) {
	return (
		<InputPrimitive
			type={type}
			data-slot="input"
			className={cn(
				"bg-background dark:bg-input/30 border-input focus-visible:border-ring aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive dark:aria-invalid:border-destructive/50 min-h-9 rounded-md border px-2 py-1 transition-colors file:min-h-6 file:text-sm/relaxed file:font-medium aria-invalid:ring-[2px] file:text-foreground placeholder:text-muted-foreground w-full min-w-0 outline-none file:inline-flex file:border-0 file:bg-transparent disabled:opacity-50",
				inputVariants({ variant }),
				// Last: 16px on small screens keeps iOS from zooming on focus.
				"text-base md:text-sm/relaxed",
				className,
			)}
			{...props}
		/>
	);
}

Input.displayName = "Input";

export { Input, inputVariants };
