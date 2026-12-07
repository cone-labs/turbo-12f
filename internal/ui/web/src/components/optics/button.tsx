import type * as React from "react";
import { Button as ButtonPrimitive } from "@base-ui/react/button";
import { cva } from "class-variance-authority";
import type { VariantProps } from "class-variance-authority";

import { cn } from "@/lib/utils";
import { Spinner } from "@/components/optics/spinner";

const buttonVariants = cva(
	"focus-visible:border-ring aria-invalid:ring-destructive/20 dark:aria-invalid:ring-destructive/40 aria-invalid:border-destructive dark:aria-invalid:border-destructive/50 border border-transparent text-xs/relaxed font-medium aria-invalid:ring-[2px] [&_svg:not([class*='size-'])]:size-4 inline-flex items-center justify-center whitespace-nowrap disabled:opacity-50 aria-disabled:opacity-50 [&_svg]:pointer-events-none shrink-0 [&_svg]:shrink-0 outline-none group/button gap-2 rounded-lg [&_svg]:size-4 aria-expanded:ring-[2px] aria-expanded:ring-ring/30 appearance-none",
	{
		variants: {
			variant: {
				default:
					"bg-primary border-primary text-primary-foreground hover:brightness-110 active:brightness-95 shadow-xs",
				secondary:
					"bg-secondary border-border text-secondary-foreground hover:brightness-110 dark:hover:brightness-125 shadow-xs",
				decorations: "shadow-xs hover:bg-muted bg-background border-input text-foreground",
				selected: "bg-foreground border-foreground text-background hover:bg-foreground/90",
				muted: "bg-muted hover:bg-accent text-foreground",
				outline:
					"border-input dark:bg-input/30 hover:brightness-[0.97] hover:text-foreground aria-expanded:bg-muted aria-expanded:text-foreground",
				ghost:
					"hover:bg-accent hover:text-foreground aria-expanded:bg-muted aria-expanded:text-foreground",
				info: "bg-info border-info text-background hover:brightness-110 active:brightness-95 shadow-xs",
				success:
					"bg-success border-success text-background hover:brightness-110 active:brightness-95 shadow-xs",
				warning:
					"bg-warning border-warning text-background hover:brightness-110 active:brightness-95 shadow-xs",
				destructive:
					"bg-destructive border-destructive text-background hover:brightness-110 active:brightness-90 shadow-xs",
				raised:
					"bg-background hover:bg-muted border-input relative border-b-2 shadow-sm text-foreground",
				link: "text-primary underline-offset-4 relative after:absolute after:bottom-0 after:inset-s-0 after:h-[1px] after:w-0 after:bg-current hover:after:w-full after:transition-[width] after:duration-(--motion-duration-press) after:ease-(--motion-ease-out) !px-0 !pb-0 [&_svg]:text-muted-foreground group [&_svg]:group-hover:text-foreground transition-colors",
			},

			size: {
				default:
					"min-h-8 gap-1.5 px-3 py-1 text-sm/relaxed has-data-[icon=inline-end]:pe-2.5 has-data-[icon=inline-start]:ps-2.5 [&_svg:not([class*='size-'])]:size-4",
				// `before:` grows the 20px box to a 24px target without clashing with the link variant's `after:` underline.
				xs: "relative min-h-5 gap-1 rounded-sm px-2 py-0.5 text-xs before:absolute before:-inset-y-0.5 before:inset-x-0 has-data-[icon=inline-end]:pe-1.5 has-data-[icon=inline-start]:ps-1.5 [&_svg:not([class*='size-'])]:size-2.5",
				sm: "min-h-7 gap-1 px-2.5 py-1 text-xs/relaxed has-data-[icon=inline-end]:pe-2 has-data-[icon=inline-start]:ps-2 [&_svg:not([class*='size-'])]:size-3.5",
				lg: "min-h-9 gap-2 px-4 py-1.5 text-sm/relaxed has-data-[icon=inline-end]:pe-3 has-data-[icon=inline-start]:ps-3 [&_svg:not([class*='size-'])]:size-4",
				icon: "size-8 [&_svg:not([class*='size-'])]:size-4",
				"icon-xs":
					"relative size-5 rounded-sm after:absolute after:-inset-0.5 [&_svg:not([class*='size-'])]:size-2.5",
				"icon-sm": "size-6 [&_svg:not([class*='size-'])]:size-3",
				"icon-lg": "size-9 [&_svg:not([class*='size-'])]:size-4",
			},
			animation: {
				// Tailwind v4's `active:scale-*` sets the `scale` property, not `transform`; list it or the press snaps.
				all: "active:scale-[0.97] duration-(--motion-duration-press) [transition-property:color,background-color,border-color,text-decoration-color,fill,stroke,opacity,box-shadow,transform,scale,filter,backdrop-filter,outline-color,--tw-gradient-from,--tw-gradient-to] ease-(--motion-ease-out)",
				colors:
					"duration-(--motion-duration-press) [transition-property:color,background-color,border-color,text-decoration-color,fill,stroke,--tw-gradient-from,--tw-gradient-to] ease-(--motion-ease-out)",
				none: "",
				"only-scale":
					"active:scale-[0.97] duration-(--motion-duration-press) [transition-property:transform,scale] ease-(--motion-ease-out)",
			},
		},
		defaultVariants: {
			variant: "default",
			size: "default",
			animation: "all",
		},
	},
);

export type ButtonProps = Omit<React.ComponentProps<typeof ButtonPrimitive>, "className"> &
	VariantProps<typeof buttonVariants> & {
		className?: string;
		/** Shows a spinner, sets `aria-busy` and blocks activation while keeping focus on the button. */
		loading?: boolean;
	};

function Button({
	className = "",
	variant = "default",
	size = "default",
	animation = "all",
	loading = false,
	disabled,
	focusableWhenDisabled,
	children,
	...props
}: ButtonProps) {
	return (
		<ButtonPrimitive
			data-slot="button"
			className={cn(
				buttonVariants({ variant, size, animation, className }),
				variant === "decorations" && "relative rounded-none squircle-none overflow-visible",
				// A pending button keeps full strength; the spinner and cursor carry the state.
				loading && "aria-busy:aria-disabled:opacity-100",
			)}
			aria-busy={loading || undefined}
			disabled={disabled || loading}
			// Native `disabled` would drop focus to <body> mid-submit.
			focusableWhenDisabled={focusableWhenDisabled || loading}
			{...props}
		>
			{loading && <Spinner aria-hidden size="size-4" />}
			{children}
			{variant === "decorations" && (
				<div className={cn("absolute -inset-s-[1px] -top-[1px] z-10")}>
					<div className="relative">
						<div className="bg-muted-foreground w-[1px] h-[5px] rounded-full absolute top-0" />
						<div className="bg-muted-foreground w-[5px] h-[1px] rounded-full absolute inset-s-0" />
					</div>
				</div>
			)}

			{variant === "decorations" && (
				<div className={cn("absolute -inset-e-[0px] -top-[1px] z-10")}>
					<div className="relative">
						<div className="bg-muted-foreground w-[1px] h-[5px] rounded-full absolute top-0" />
						<div className="bg-muted-foreground w-[5px] h-[1px] rounded-full absolute -inset-s-[4.5px]" />
					</div>
				</div>
			)}

			{variant === "decorations" && (
				<div className={cn("absolute -inset-s-[1px] -bottom-[0px] z-10")}>
					<div className="relative">
						<div className="bg-muted-foreground w-[1px] h-[5px] rounded-full absolute -top-[4.5px]" />
						<div className="bg-muted-foreground w-[5px] h-[1px] rounded-full absolute inset-s-0" />
					</div>
				</div>
			)}

			{variant === "decorations" && (
				<div className={cn("absolute -inset-e-[0px] -bottom-[0px] z-10")}>
					<div className="relative">
						<div className="bg-muted-foreground w-[1px] h-[5px] rounded-full absolute -top-[4.5px]" />
						<div className="bg-muted-foreground w-[5px] h-[1px] rounded-full absolute -inset-s-[4.5px]" />
					</div>
				</div>
			)}
		</ButtonPrimitive>
	);
}

Button.displayName = "Button";

export { Button, buttonVariants };
