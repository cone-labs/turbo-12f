import type * as React from "react";
import { mergeProps } from "@base-ui/react/merge-props";
import { useRender } from "@base-ui/react/use-render";
import { cva } from "class-variance-authority";
import type { VariantProps } from "class-variance-authority";

import { cn } from "@/lib/utils";

function Empty({ className = "", ...props }: React.ComponentProps<"div">) {
	return (
		<div
			data-slot="empty"
			className={cn(
				"gap-4 rounded-xl border-dashed p-6 flex w-full min-w-0 flex-1 flex-col items-center justify-center text-center text-pretty",
				className,
			)}
			{...props}
		/>
	);
}

function EmptyHeader({ className = "", ...props }: React.ComponentProps<"div">) {
	return (
		<div
			data-slot="empty-header"
			className={cn("gap-1 flex max-w-sm flex-col items-center", className)}
			{...props}
		/>
	);
}

const emptyMediaVariants = cva(
	"mb-2 flex shrink-0 items-center justify-center [&_svg]:pointer-events-none [&_svg]:shrink-0",
	{
		variants: {
			variant: {
				default: "bg-transparent",
				icon: "bg-muted text-foreground flex size-8 shrink-0 items-center justify-center rounded-md [&_svg:not([class*='size-'])]:size-4",
			},
		},
		defaultVariants: {
			variant: "default",
		},
	},
);

function EmptyMedia({
	className = "",
	variant = "default",
	...props
}: React.ComponentProps<"div"> & VariantProps<typeof emptyMediaVariants>) {
	return (
		<div
			data-slot="empty-icon"
			data-variant={variant}
			className={cn(emptyMediaVariants({ variant, className }))}
			{...props}
		/>
	);
}

export type EmptyTitleProps = useRender.ComponentProps<"h3">;

// A heading so heading navigation finds it; pass `render={<h2 />}` to change the level.
function EmptyTitle({ className = "", render, ...props }: EmptyTitleProps) {
	return useRender({
		defaultTagName: "h3",
		render,
		props: mergeProps<"h3">(
			{
				"data-slot": "empty-title",
				className: cn("text-sm font-medium", className),
			} as React.ComponentProps<"h3">,
			props,
		),
	});
}

function EmptyDescription({ className = "", ...props }: React.ComponentProps<"div">) {
	return (
		<div
			data-slot="empty-description"
			className={cn(
				"text-sm/relaxed text-muted-foreground [&>a:hover]:text-primary [&>a]:underline [&>a]:underline-offset-4",
				className,
			)}
			{...props}
		/>
	);
}

function EmptyContent({ className = "", ...props }: React.ComponentProps<"div">) {
	return (
		<div
			data-slot="empty-content"
			className={cn(
				"gap-2 text-sm/relaxed flex w-full max-w-sm min-w-0 flex-col items-center text-pretty",
				className,
			)}
			{...props}
		/>
	);
}

Empty.displayName = "Empty";
EmptyHeader.displayName = "EmptyHeader";
EmptyTitle.displayName = "EmptyTitle";
EmptyDescription.displayName = "EmptyDescription";
EmptyContent.displayName = "EmptyContent";
EmptyMedia.displayName = "EmptyMedia";

export { Empty, EmptyHeader, EmptyTitle, EmptyDescription, EmptyContent, EmptyMedia };
