"use client";

import type * as React from "react";
import { createContext, useContext } from "react";
import { Dialog as DialogPrimitive } from "@base-ui/react/dialog";
import { XIcon } from "lucide-react";

import { cn } from "@/lib/utils";
import { Button } from "@/components/optics/button";

const cssAnimationPresets = {
	none: "transition-none",
	scale: [
		`[transition-property:scale,opacity,translate]`,
		`data-starting-style:opacity-0 data-ending-style:opacity-0 max-sm:opacity-[calc(1-min(var(--nested-dialogs),1))] max-sm:data-starting-style:translate-y-4 max-sm:data-ending-style:translate-y-4 max-sm:data-starting-style:scale-98 max-sm:data-ending-style:scale-98 max-sm:origin-bottom`,
		`sm:-translate-y-[calc(2rem*var(--nested-dialogs))] sm:scale-[calc(1-0.1*var(--nested-dialogs))] sm:data-starting-style:scale-98 sm:data-ending-style:scale-98 sm:data-nested:data-ending-style:translate-y-8 sm:data-nested:data-starting-style:translate-y-8`,
	],
};

// Enters and exits ease out; nothing bounces. Panels enter at the overlay duration and exit at the popover one.
const modalTransition =
	"duration-(--motion-duration-overlay) data-ending-style:duration-(--motion-duration-popover) ease-(--motion-ease-out)";

interface DialogContextValue {
	modal: boolean | "trap-focus";
}

const DialogContext = createContext<DialogContextValue | undefined>(undefined);

function useDialog() {
	const context = useContext(DialogContext);
	if (!context) {
		throw new Error("useDialog must be used within a DialogProvider");
	}
	return context;
}

function Dialog({ modal = true, ...props }: React.ComponentProps<typeof DialogPrimitive.Root>) {
	return (
		<DialogContext.Provider value={{ modal }}>
			<DialogPrimitive.Root data-slot="dialog" modal={modal} {...props} />
		</DialogContext.Provider>
	);
}

function DialogTrigger(props: React.ComponentProps<typeof DialogPrimitive.Trigger>) {
	return <DialogPrimitive.Trigger data-slot="dialog-trigger" {...props} />;
}

function DialogViewport(props: React.ComponentProps<typeof DialogPrimitive.Viewport>) {
	return <DialogPrimitive.Viewport data-slot="dialog-viewport" {...props} />;
}

function DialogPortal(props: React.ComponentProps<typeof DialogPrimitive.Portal>) {
	return <DialogPrimitive.Portal data-slot="dialog-portal" {...props} />;
}

function DialogBackdrop({
	className = "",
	...props
}: Omit<React.ComponentProps<typeof DialogPrimitive.Backdrop>, "className"> & {
	className?: string;
}) {
	return (
		<DialogPrimitive.Backdrop
			data-slot="dialog-backdrop"
			render={
				<div
					key="dialog-backdrop"
					className={cn(
						"fixed inset-0 bg-(--color-fd-overlay) backdrop-blur-sm z-50 overflow-hidden overscroll-contain transition-opacity duration-(--motion-duration-popover) data-ending-style:opacity-0 data-starting-style:opacity-0 supports-[-webkit-touch-callout:none]:absolute",
						className,
					)}
				/>
			}
			{...props}
		/>
	);
}

function DialogPopup({
	className = "",
	animationPreset = "scale",
	children = null,
	reduceMotion = false,
	showCloseButton = true,
	containerClassName = "",
	...rest
}: Omit<React.ComponentProps<typeof DialogPrimitive.Popup>, "className"> & {
	className?: string;
	animationPreset?: keyof typeof cssAnimationPresets;
	reduceMotion?: boolean;
	showCloseButton?: boolean;
	containerClassName?: string;
}) {
	const { modal } = useDialog();

	const cssAnimationConfig = reduceMotion ? cssAnimationPresets.none : cssAnimationPresets[animationPreset];
	const cssTransitionConfig = reduceMotion ? "" : modalTransition;

	return (
		<DialogPortal>
			{/* `reduceMotion` covers the backdrop too: a palette opened from a shortcut appears in one frame. */}
			{modal && <DialogBackdrop className={reduceMotion ? "transition-none" : ""} />}
			<div className="fixed inset-0 z-50">
				<div className="flex h-dvh flex-col items-center justify-center-safe overflow-hidden overscroll-contain sm:overflow-y-auto sm:p-4">
					<DialogPrimitive.Popup
						data-slot="dialog-popup"
						render={
							<div
								key="dialog-popup"
								className={cn(
									"relative row-start-2 grid w-full min-w-0 gap-4 border bg-muted p-2 shadow-lg",
									"max-w-[calc(100%-2rem)] rounded-3xl sm:max-w-lg",
									"max-sm:overflow-y-auto max-sm:overscroll-contain max-sm:border-none",
									cssTransitionConfig,
									cssAnimationConfig,
									// Reduced motion keeps the fade and drops the movement.
									"motion-reduce:[transition-property:opacity]",
									className,
								)}
							>
								<div
									className={cn(
										"bg-background flex flex-col w-full gap-8 rounded-xl pt-6 px-6 pb-0 shadow-lg sm:max-w-lg overflow-hidden",
										// The close button sits over the header's top-end corner; keep the title out from under it.
										showCloseButton &&
											"[&_[data-slot=dialog-header]]:px-6 sm:[&_[data-slot=dialog-header]]:ps-0",
										containerClassName,
									)}
								>
									{children}
									{showCloseButton && (
										<DialogPrimitive.Close
											data-slot="dialog-close"
											render={
												<Button
													variant="outline"
													size="icon"
													className="rounded-full squircle-none size-6 p-0 -me-4 -mt-2 absolute top-6 inset-e-8"
												>
													<XIcon className="!size-4" />
													<span className="sr-only">Close</span>
												</Button>
											}
										/>
									)}
								</div>
							</div>
						}
						{...rest}
					/>
				</div>
			</div>
		</DialogPortal>
	);
}

function DialogHeader({ className, ...props }: React.ComponentProps<"div">) {
	return (
		<div
			data-slot="dialog-header"
			className={cn("flex flex-col gap-2 text-center sm:text-start", className)}
			{...props}
		/>
	);
}

function DialogFooter({ className, ...props }: React.ComponentProps<"div">) {
	return (
		<div
			data-slot="dialog-footer"
			className={cn(
				"flex flex-col-reverse gap-2 mt-auto sm:-mx-6 sm:mt-2 sm:flex-row sm:justify-end sm:rounded-b-xl sm:border-t sm:border-border/60 sm:bg-muted/50 sm:px-6 sm:py-4",
				className,
			)}
			{...props}
		/>
	);
}

function DialogTitle({
	className,
	...props
}: Omit<React.ComponentProps<typeof DialogPrimitive.Title>, "className"> & {
	className?: string;
}) {
	const { modal } = useDialog();
	return (
		<DialogPrimitive.Title
			data-slot="dialog-title"
			render={modal ? <h1 /> : undefined}
			className={cn("text-lg leading-none font-semibold", className)}
			{...props}
		/>
	);
}

function DialogDescription({
	className,
	...props
}: Omit<React.ComponentProps<typeof DialogPrimitive.Description>, "className"> & {
	className?: string;
}) {
	return (
		<DialogPrimitive.Description
			data-slot="dialog-description"
			className={cn("text-muted-foreground text-sm", className)}
			{...props}
		/>
	);
}

function DialogClose(props: React.ComponentProps<typeof DialogPrimitive.Close>) {
	return <DialogPrimitive.Close data-slot="dialog-close" {...props} />;
}

Dialog.displayName = "Dialog";
DialogClose.displayName = "DialogClose";
DialogPopup.displayName = "DialogPopup";
DialogDescription.displayName = "DialogDescription";
DialogFooter.displayName = "DialogFooter";
DialogHeader.displayName = "DialogHeader";
DialogBackdrop.displayName = "DialogBackdrop";
DialogViewport.displayName = "DialogViewport";
DialogPortal.displayName = "DialogPortal";
DialogTitle.displayName = "DialogTitle";
DialogTrigger.displayName = "DialogTrigger";

export {
	Dialog,
	DialogClose,
	DialogPopup,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogBackdrop,
	DialogViewport,
	DialogPortal,
	DialogTitle,
	DialogTrigger,
};
