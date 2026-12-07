"use client";

import * as React from "react";
import { AlertDialog as AlertDialogPrimitive } from "@base-ui/react/alert-dialog";

import { cn } from "@/lib/utils";
import { Button, buttonVariants } from "@/components/optics/button";
import { X } from "lucide-react";

function AlertDialog({ ...props }: React.ComponentProps<typeof AlertDialogPrimitive.Root>) {
	return <AlertDialogPrimitive.Root data-slot="alert-dialog" {...props} />;
}

function AlertDialogTrigger({
	...props
}: React.ComponentProps<typeof AlertDialogPrimitive.Trigger>) {
	return <AlertDialogPrimitive.Trigger data-slot="alert-dialog-trigger" {...props} />;
}

function AlertDialogPortal({ ...props }: React.ComponentProps<typeof AlertDialogPrimitive.Portal>) {
	return <AlertDialogPrimitive.Portal data-slot="alert-dialog-portal" {...props} />;
}

export type AlertDialogOverlayProps = Omit<
	React.ComponentProps<typeof AlertDialogPrimitive.Backdrop>,
	"className"
> & {
	className?: string;
};

function AlertDialogOverlay({ className = "", ...props }: AlertDialogOverlayProps) {
	return (
		<AlertDialogPrimitive.Backdrop
			data-slot="alert-dialog-overlay"
			render={
				<div
					className={cn(
						"fixed inset-0 z-50 bg-(--color-fd-overlay) backdrop-blur-sm transition-opacity duration-(--motion-duration-popover) data-ending-style:opacity-0 data-starting-style:opacity-0",
						className,
					)}
				/>
			}
			{...props}
		/>
	);
}

export type AlertDialogContentProps = Omit<
	React.ComponentProps<typeof AlertDialogPrimitive.Popup>,
	"className"
> & {
	className?: string;
};

function AlertDialogContent({
	className = "",
	children = null,
	...props
}: AlertDialogContentProps) {
	return (
		<AlertDialogPortal>
			<AlertDialogOverlay />
			<div className="fixed inset-0 z-50 flex items-center justify-center p-4">
				<AlertDialogPrimitive.Popup
					data-slot="alert-dialog-content"
					render={
						<div
							className={cn(
								"bg-muted z-50 grid max-h-full w-full max-w-[calc(100%-2rem)] gap-4 overflow-y-auto overscroll-contain rounded-3xl border p-2 shadow-lg duration-(--motion-duration-overlay) data-ending-style:duration-(--motion-duration-popover) ease-(--motion-ease-out) sm:max-w-lg transition-[opacity,scale] data-ending-style:opacity-0 data-starting-style:opacity-0 data-ending-style:scale-98 data-starting-style:scale-98",
								className,
							)}
						>
							<div className="bg-background grid w-full gap-8 rounded-xl p-6 px-6 shadow-lg sm:max-w-lg">
								{children}
							</div>
						</div>
					}
					{...props}
				/>
			</div>
		</AlertDialogPortal>
	);
}

function AlertDialogHeader({ className = "", ...props }: React.ComponentProps<"div">) {
	return (
		<div
			data-slot="alert-dialog-header"
			className={cn("flex flex-col gap-2 text-center sm:text-start", className)}
			{...props}
		/>
	);
}

function AlertDialogFooter({ className = "", ...props }: React.ComponentProps<"div">) {
	return (
		<div
			data-slot="alert-dialog-footer"
			className={cn("flex flex-col-reverse gap-2 sm:flex-row sm:justify-end", className)}
			{...props}
		/>
	);
}

export type AlertDialogTitleProps = Omit<
	React.ComponentProps<typeof AlertDialogPrimitive.Title>,
	"className"
> & {
	className?: string;
};

function AlertDialogTitle({ className = "", ...props }: AlertDialogTitleProps) {
	return (
		<AlertDialogPrimitive.Title
			data-slot="alert-dialog-title"
			className={cn("text-lg font-semibold", className)}
			{...props}
		/>
	);
}

export type AlertDialogDescriptionProps = Omit<
	React.ComponentProps<typeof AlertDialogPrimitive.Description>,
	"className"
> & {
	className?: string;
};

function AlertDialogDescription({ className = "", ...props }: AlertDialogDescriptionProps) {
	return (
		<AlertDialogPrimitive.Description
			data-slot="alert-dialog-description"
			className={cn("text-muted-foreground text-sm text-balance", className)}
			{...props}
		/>
	);
}

export type AlertDialogCloseButtonProps = Omit<
	React.ComponentProps<typeof AlertDialogPrimitive.Close>,
	"className"
> & {
	className?: string;
};

function AlertDialogAction({ className = "", ...props }: AlertDialogCloseButtonProps) {
	return <AlertDialogPrimitive.Close className={cn(buttonVariants(), className)} {...props} />;
}

function AlertDialogCancel({ className = "", ...props }: AlertDialogCloseButtonProps) {
	return (
		<AlertDialogPrimitive.Close
			className={cn(buttonVariants({ variant: "raised" }), className)}
			{...props}
		/>
	);
}

function AlertDialogIcon({ className = "", children = null }: React.ComponentProps<"div">) {
	return (
		<div className="w-full flex items-start justify-between -mt-2">
			<div className={cn("flex items-center justify-center gap-2.5 -ms-2", className)}>
				{children}
			</div>

			<AlertDialogPrimitive.Close
				render={
					<Button
						variant="outline"
						size="icon"
						className="rounded-full squircle-none size-6 p-0 -me-4 -mt-2"
					>
						<X className="!size-4" />
						<span className="sr-only">Close</span>
					</Button>
				}
			/>
		</div>
	);
}

AlertDialog.displayName = "AlertDialog";
AlertDialogPortal.displayName = "AlertDialogPortal";
AlertDialogOverlay.displayName = "AlertDialogOverlay";
AlertDialogTrigger.displayName = "AlertDialogTrigger";
AlertDialogContent.displayName = "AlertDialogContent";
AlertDialogHeader.displayName = "AlertDialogHeader";
AlertDialogFooter.displayName = "AlertDialogFooter";
AlertDialogTitle.displayName = "AlertDialogTitle";
AlertDialogDescription.displayName = "AlertDialogDescription";
AlertDialogAction.displayName = "AlertDialogAction";
AlertDialogCancel.displayName = "AlertDialogCancel";
AlertDialogIcon.displayName = "AlertDialogIcon";

export {
	AlertDialog,
	AlertDialogPortal,
	AlertDialogOverlay,
	AlertDialogTrigger,
	AlertDialogContent,
	AlertDialogHeader,
	AlertDialogFooter,
	AlertDialogTitle,
	AlertDialogDescription,
	AlertDialogAction,
	AlertDialogCancel,
	AlertDialogIcon,
};
