import type * as React from "react";
import { cn } from "@/lib/utils";

/** Decorative placeholder, hidden from assistive tech: set `aria-busy` on the region it stands in for. */
function Skeleton({ className = "", ...props }: React.ComponentProps<"div">) {
	return (
		<div
			aria-hidden="true"
			data-slot="skeleton"
			className={cn("bg-muted rounded-md animate-pulse", className)}
			{...props}
		/>
	);
}

Skeleton.displayName = "Skeleton";

export { Skeleton };
