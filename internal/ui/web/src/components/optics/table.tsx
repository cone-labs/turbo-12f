"use client";

import type * as React from "react";

import { cn } from "@/lib/utils";

export type TableProps = React.ComponentProps<"table"> & {
	/** Names the scrollable region around the table, e.g. "Invoices". */
	containerLabel?: string;
};

function Table({ className = "", containerLabel = undefined, ...props }: TableProps) {
	return (
		// Wide tables scroll sideways: the container takes focus so keyboards can scroll it, and fades its edges as the cue.
		<div
			data-slot="table-container"
			role="region"
			aria-label={containerLabel}
			tabIndex={0}
			data-focus-inset
			className="relative w-full scroll-fade-x"
		>
			<table
				data-slot="table"
				className={cn("w-full caption-bottom text-sm", className)}
				{...props}
			/>
		</div>
	);
}

function TableHeader({ className = "", ...props }: React.ComponentProps<"thead">) {
	return <thead data-slot="table-header" className={cn("[&_tr]:border-b", className)} {...props} />;
}

function TableBody({ className = "", ...props }: React.ComponentProps<"tbody">) {
	return (
		<tbody
			data-slot="table-body"
			className={cn("[&_tr:last-child]:border-0", className)}
			{...props}
		/>
	);
}

function TableFooter({ className = "", ...props }: React.ComponentProps<"tfoot">) {
	return (
		<tfoot
			data-slot="table-footer"
			className={cn("bg-muted/50 border-t font-medium [&>tr]:last:border-b-0", className)}
			{...props}
		/>
	);
}

function TableRow({ className = "", ...props }: React.ComponentProps<"tr">) {
	return (
		<tr
			data-slot="table-row"
			className={cn(
				"hover:bg-muted/50 data-[state=selected]:bg-muted border-b transition-colors",
				className,
			)}
			{...props}
		/>
	);
}

function TableHead({ className = "", ...props }: React.ComponentProps<"th">) {
	return (
		<th
			data-slot="table-head"
			className={cn(
				"text-muted-foreground h-10 px-4 text-start text-xs align-middle font-medium whitespace-nowrap [&:has([role=checkbox])]:pe-0",
				className,
			)}
			{...props}
		/>
	);
}

function TableCell({ className = "", ...props }: React.ComponentProps<"td">) {
	return (
		<td
			data-slot="table-cell"
			className={cn(
				"px-4 py-3 align-middle whitespace-nowrap [&:has([role=checkbox])]:pe-0",
				className,
			)}
			{...props}
		/>
	);
}

function TableCaption({ className = "", ...props }: React.ComponentProps<"caption">) {
	return (
		<caption
			data-slot="table-caption"
			className={cn("text-muted-foreground mt-4 text-xs", className)}
			{...props}
		/>
	);
}

Table.displayName = "Table";
TableHeader.displayName = "TableHeader";
TableBody.displayName = "TableBody";
TableFooter.displayName = "TableFooter";
TableHead.displayName = "TableHead";
TableRow.displayName = "TableRow";
TableCell.displayName = "TableCell";
TableCaption.displayName = "TableCaption";

export { Table, TableHeader, TableBody, TableFooter, TableHead, TableRow, TableCell, TableCaption };
