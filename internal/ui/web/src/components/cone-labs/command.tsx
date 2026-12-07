"use client";

import { Separator as SeparatorPrimitive } from "@base-ui/react/separator";
import { SearchIcon } from "lucide-react";
import * as React from "react";

import { cn } from "@/lib/utils";
import {
	Dialog,
	DialogDescription,
	DialogHeader,
	DialogPopup,
	DialogTitle,
} from "@/components/cone-labs/dialog";
import { ScrollArea } from "@/components/cone-labs/scroll-area";

interface CommandContextValue {
	search: string;
	setSearch: (value: string) => void;
	setActiveElement: (el: HTMLElement | null) => void;
	dialogTitle: string | null;
	shouldFilter: boolean;
	filter?: (value: string, search: string, keywords?: Array<string>) => number;
	listId: string;
	hasResults: boolean;
}

const CommandContext = React.createContext<CommandContextValue | null>(null);
// The dialog's title, so the palette's field is named after it; null outside a CommandDialog.
const CommandDialogContext = React.createContext<string | null>(null);

function useCommandContext(): CommandContextValue {
	const context = React.useContext(CommandContext);
	if (!context) {
		throw new Error("Command components must be used within <Command />.");
	}
	return context;
}

function getNodeText(node: React.ReactNode): string {
	if (typeof node === "string" || typeof node === "number") {
		return String(node);
	}
	if (Array.isArray(node)) {
		return node.map(getNodeText).join(" ");
	}
	if (React.isValidElement<{ children?: React.ReactNode }>(node)) {
		return getNodeText(node.props.children);
	}
	return "";
}

function formatResultCount(count: number): string {
	if (count === 0) {
		return "No results";
	}
	const noun = new Intl.PluralRules(undefined).select(count) === "one" ? "result" : "results";
	return `${new Intl.NumberFormat(undefined).format(count)} ${noun}`;
}

function defaultCommandFilter(value: string, search: string, keywords?: Array<string>): number {
	const normalizedSearch = search.trim().toLowerCase();
	if (!normalizedSearch) {
		return 1;
	}
	const haystack = `${value} ${(keywords ?? []).join(" ")}`.toLowerCase();
	const terms = normalizedSearch.split(/\s+/).filter(Boolean);
	return terms.every((term) => haystack.includes(term)) ? 1 : 0;
}

export type CommandProps = Omit<React.ComponentProps<"div">, "onChange"> & {
	shouldFilter?: boolean;
	filter?: (value: string, search: string, keywords?: Array<string>) => number;
	loop?: boolean;
};

function Command({
	className = "",
	children,
	shouldFilter = true,
	filter,
	loop = true,
	onKeyDown,
	...props
}: CommandProps) {
	const [search, setSearchState] = React.useState("");
	const rootRef = React.useRef<HTMLDivElement>(null);
	const activeElementRef = React.useRef<HTMLElement | null>(null);
	const dialogTitle = React.useContext(CommandDialogContext);
	const listId = React.useId();
	const [resultCount, setResultCount] = React.useState(0);

	const getEnabledItems = React.useCallback((): Array<HTMLElement> => {
		if (!rootRef.current) {
			return [];
		}
		return Array.from(
			rootRef.current.querySelectorAll<HTMLElement>(
				'[data-slot="command-item"]:not([data-disabled="true"])',
			),
		);
	}, []);

	const setActiveElement = React.useCallback((nextEl: HTMLElement | null) => {
		if (!rootRef.current) {
			return;
		}
		const prevSelected = rootRef.current.querySelectorAll<HTMLElement>(
			'[data-slot="command-item"][data-selected="true"]',
		);
		for (const item of prevSelected) {
			if (item !== nextEl) {
				item.removeAttribute("data-selected");
				item.setAttribute("aria-selected", "false");
			}
		}
		if (nextEl && nextEl.getAttribute("data-disabled") !== "true") {
			nextEl.setAttribute("data-selected", "true");
			nextEl.setAttribute("aria-selected", "true");
			activeElementRef.current = nextEl;
			const input = rootRef.current.querySelector<HTMLInputElement>('[data-slot="command-input"]');
			if (input && nextEl.id) {
				input.setAttribute("aria-activedescendant", nextEl.id);
			}
		} else {
			activeElementRef.current = null;
			const input = rootRef.current.querySelector<HTMLInputElement>('[data-slot="command-input"]');
			input?.removeAttribute("aria-activedescendant");
		}
	}, []);

	const setSearch = React.useCallback((value: string) => {
		setSearchState(value);
	}, []);

	// Items filter themselves out by returning null, so read what actually rendered after the query or the
	// item list changes (items can arrive after the palette opens): keep a live item active and count results.
	React.useEffect(() => {
		const items = getEnabledItems();
		const current = activeElementRef.current;
		if (!current || !items.includes(current)) {
			setActiveElement(items[0] ?? null);
		}
		setResultCount(rootRef.current?.querySelectorAll('[data-slot="command-item"]').length ?? 0);
	}, [search, children, getEnabledItems, setActiveElement]);

	const handleKeyDown = (event: React.KeyboardEvent<HTMLDivElement>) => {
		onKeyDown?.(event);
		if (event.defaultPrevented) {
			return;
		}
		// Enter and arrows confirm or navigate an IME composition, not the list.
		if (event.nativeEvent.isComposing) {
			return;
		}
		// Keys on a button or link inside the palette (a refresh or retry control) belong to that control.
		if (event.target instanceof Element && event.target.closest("button, a[href]")) {
			return;
		}
		const items = getEnabledItems();
		if (items.length === 0) {
			return;
		}
		const currentIndex = activeElementRef.current ? items.indexOf(activeElementRef.current) : -1;

		if (event.key === "ArrowDown") {
			event.preventDefault();
			const nextIndex =
				currentIndex === -1
					? 0
					: loop
						? (currentIndex + 1) % items.length
						: Math.min(currentIndex + 1, items.length - 1);
			const nextItem = items[nextIndex] ?? null;
			setActiveElement(nextItem);
			nextItem?.scrollIntoView({ block: "nearest" });
		} else if (event.key === "ArrowUp") {
			event.preventDefault();
			const prevIndex = currentIndex <= 0 ? (loop ? items.length - 1 : 0) : currentIndex - 1;
			const prevItem = items[prevIndex] ?? null;
			setActiveElement(prevItem);
			prevItem?.scrollIntoView({ block: "nearest" });
		} else if (event.key === "Home") {
			event.preventDefault();
			const firstItem = items[0] ?? null;
			setActiveElement(firstItem);
			firstItem?.scrollIntoView({ block: "nearest" });
		} else if (event.key === "End") {
			event.preventDefault();
			const lastItem = items.at(-1) ?? null;
			setActiveElement(lastItem);
			lastItem?.scrollIntoView({ block: "nearest" });
		} else if (event.key === "Enter") {
			const targetItem =
				activeElementRef.current && items.includes(activeElementRef.current)
					? activeElementRef.current
					: (items[0] ?? null);
			if (targetItem) {
				event.preventDefault();
				targetItem.click();
			}
		}
	};

	const contextValue: CommandContextValue = {
		search,
		setSearch,
		setActiveElement,
		dialogTitle,
		shouldFilter,
		filter,
		listId,
		hasResults: resultCount > 0,
	};

	return (
		<CommandContext.Provider value={contextValue}>
			<div
				ref={rootRef}
				data-slot="command"
				onKeyDown={handleKeyDown}
				className={cn(
					"bg-popover text-popover-foreground flex h-full w-full flex-col overflow-hidden rounded-2xl",
					className,
				)}
				{...props}
			>
				{children}
				<div role="status" className="sr-only">
					{search.trim() ? formatResultCount(resultCount) : ""}
				</div>
			</div>
		</CommandContext.Provider>
	);
}

export type CommandDialogProps = Omit<React.ComponentProps<typeof Dialog>, "children"> & {
	title?: string;
	description?: string;
	children?: React.ReactNode;
	className?: string;
	showCloseButton?: boolean;
};

function CommandDialog({
	title = "Command palette",
	description = "Search for a command to run…",
	children = null,
	className = "",
	showCloseButton = false,
	...props
}: CommandDialogProps) {
	return (
		<Dialog {...props}>
			{/* Opened from a shortcut: the palette appears at once, like the result of a keypress. */}
			<DialogPopup
				className={cn("overflow-hidden", className)}
				showCloseButton={showCloseButton}
				containerClassName="p-0"
				reduceMotion
			>
				<DialogHeader className="sr-only">
					<DialogTitle>{title}</DialogTitle>
					<DialogDescription>{description}</DialogDescription>
				</DialogHeader>
				<CommandDialogContext.Provider value={title}>
					<Command className="[&_[data-slot=command-group-heading]]:text-muted-foreground **:data-[slot=command-input-wrapper]:min-h-12 [&_[data-slot=command-group-heading]]:px-2 [&_[data-slot=command-group-heading]]:font-medium [&_[data-slot=command-group]]:px-2 [&_[data-slot=command-group]:not([hidden])_~[data-slot=command-group]]:pt-0 [&_[data-slot=command-input-wrapper]_svg]:h-5 [&_[data-slot=command-input-wrapper]_svg]:w-5 [&_[data-slot=command-input]]:min-h-12 [&_[data-slot=command-item]]:px-2 [&_[data-slot=command-item]]:py-3 [&_[data-slot=command-item]_svg]:h-5 [&_[data-slot=command-item]_svg]:w-5">
						{children}
					</Command>
				</CommandDialogContext.Provider>
			</DialogPopup>
		</Dialog>
	);
}

export type CommandInputProps = Omit<React.ComponentProps<"input">, "value" | "onChange"> & {
	value?: string;
	onValueChange?: (search: string) => void;
	onChange?: React.ChangeEventHandler<HTMLInputElement>;
	/** Controls shown after the field, inside its row (e.g. a refresh button). */
	endAdornment?: React.ReactNode;
};

function CommandInput({
	className = "",
	value: controlledValue,
	onValueChange,
	onChange,
	endAdornment = null,
	...props
}: CommandInputProps) {
	const { search, setSearch, dialogTitle, listId, hasResults } = useCommandContext();
	const currentValue = controlledValue ?? search;

	React.useEffect(() => {
		if (controlledValue !== undefined && controlledValue !== search) {
			setSearch(controlledValue);
		}
	}, [controlledValue, search, setSearch]);

	const handleChange = (event: React.ChangeEvent<HTMLInputElement>) => {
		const nextValue = event.target.value;
		if (controlledValue === undefined) {
			setSearch(nextValue);
		}
		onValueChange?.(nextValue);
		onChange?.(event);
	};

	return (
		// The input fills the row and carries the inset focus outline, so the ring is a padded rounded field around the
		// icon and text instead of a box taller than the row with the text against its edge.
		<div
			data-slot="command-input-wrapper"
			className="relative flex items-center gap-1 border-b bg-background p-1.5"
		>
			<SearchIcon aria-hidden className="pointer-events-none absolute start-4 size-4 opacity-50" />
			<input
				data-slot="command-input"
				role="combobox"
				aria-label={dialogTitle ?? "Search commands"}
				aria-expanded={hasResults}
				aria-controls={listId}
				aria-autocomplete="list"
				autoComplete="off"
				data-focus-inset
				spellCheck={false}
				autoCorrect="off"
				value={currentValue}
				onChange={handleChange}
				className={cn(
					"placeholder:text-muted-foreground h-9 w-full min-w-0 rounded-lg bg-transparent ps-9 pe-2 text-base md:text-sm disabled:opacity-50",
					className,
				)}
				{...props}
			/>
			{endAdornment}
		</div>
	);
}

export type CommandListProps = React.ComponentProps<"div">;

function CommandList({ className = "", children, ...props }: CommandListProps) {
	const { listId } = useCommandContext();

	return (
		// A column flex root lets the viewport shrink to the max height and scroll; a plain block root would
		// let it grow to its content and clip it.
		<ScrollArea
			className={cn(
				"flex max-h-[300px] flex-col [&:has([data-slot=command-item])_[data-slot=command-empty]]:hidden",
				className,
			)}
			viewportClassName="min-h-0 scroll-py-1 overscroll-contain"
		>
			{/* The input's aria-controls points here, so the context id wins over a consumer id. */}
			<div
				data-slot="command-list"
				role="listbox"
				className="overflow-x-hidden"
				{...props}
				id={listId}
			>
				{children}
			</div>
		</ScrollArea>
	);
}

export type CommandEmptyProps = React.ComponentProps<"div">;

function CommandEmpty({ className = "", ...props }: CommandEmptyProps) {
	return (
		<div
			data-slot="command-empty"
			className={cn("py-6 text-center text-sm", className)}
			{...props}
		/>
	);
}

export type CommandGroupProps = React.ComponentProps<"div"> & {
	heading?: React.ReactNode;
};

function CommandGroup({ className = "", heading, children, ...props }: CommandGroupProps) {
	const headingId = React.useId();

	return (
		<div
			data-slot="command-group"
			role="group"
			aria-labelledby={heading ? headingId : undefined}
			className={cn(
				"text-foreground overflow-hidden p-1 [&:not(:has([data-slot=command-item]))]:hidden",
				className,
			)}
			{...props}
		>
			{heading && (
				<div
					id={headingId}
					data-slot="command-group-heading"
					className="text-muted-foreground px-2 py-1.5 text-xs font-medium"
				>
					{heading}
				</div>
			)}
			<div data-slot="command-group-items">{children}</div>
		</div>
	);
}

export type CommandSeparatorProps = React.ComponentProps<typeof SeparatorPrimitive>;

function CommandSeparator({ className = "", ...props }: CommandSeparatorProps) {
	return (
		<SeparatorPrimitive
			data-slot="command-separator"
			className={cn(
				"bg-border -mx-1 hidden h-px [[data-slot=command-group]:has([data-slot=command-item])~&:has(~[data-slot=command-group]:has([data-slot=command-item]))]:block",
				className,
			)}
			{...props}
		/>
	);
}

export type CommandItemProps = Omit<React.ComponentProps<"div">, "onSelect"> & {
	disabled?: boolean;
	value?: string;
	keywords?: Array<string>;
	onSelect?: (value: string) => void;
};

function CommandItem({
	className = "",
	disabled = false,
	value,
	keywords,
	onSelect,
	onClick,
	onPointerMove,
	children,
	id,
	...props
}: CommandItemProps) {
	const { search, setActiveElement, shouldFilter, filter } = useCommandContext();
	const generatedId = React.useId();
	const itemId = id ?? generatedId;
	const resolvedValue = React.useMemo(
		() => (value ?? getNodeText(children)).trim(),
		[value, children],
	);

	const score = shouldFilter
		? (filter ?? defaultCommandFilter)(resolvedValue, search, keywords)
		: 1;

	if (score <= 0) {
		return null;
	}

	const handleClick = (event: React.MouseEvent<HTMLDivElement>) => {
		onClick?.(event);
		if (event.defaultPrevented || disabled) {
			return;
		}
		onSelect?.(resolvedValue);
	};

	const handlePointerMove = (event: React.PointerEvent<HTMLDivElement>) => {
		onPointerMove?.(event);
		if (!disabled) {
			setActiveElement(event.currentTarget);
		}
	};

	return (
		<div
			id={itemId}
			data-slot="command-item"
			role="option"
			aria-selected={false}
			aria-disabled={disabled || undefined}
			data-disabled={disabled ? "true" : undefined}
			data-value={resolvedValue}
			onClick={handleClick}
			onPointerMove={handlePointerMove}
			className={cn(
				"data-[selected=true]:bg-accent data-[selected=true]:text-accent-foreground data-[selected=true]:outline-2 data-[selected=true]:-outline-offset-2 data-[selected=true]:outline-ring [&_svg:not([class*='text-'])]:text-muted-foreground relative flex cursor-default items-center gap-2 rounded-lg px-2 py-1.5 text-xs/relaxed outline-hidden select-none data-[disabled=true]:pointer-events-none data-[disabled=true]:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
				className,
			)}
			{...props}
		>
			{children}
		</div>
	);
}

function CommandShortcut({ className = "", ...props }: React.ComponentProps<"span">) {
	return (
		<span
			data-slot="command-shortcut"
			className={cn("text-muted-foreground ms-auto text-xs tracking-widest", className)}
			{...props}
		/>
	);
}

Command.displayName = "Command";
CommandDialog.displayName = "CommandDialog";
CommandInput.displayName = "CommandInput";
CommandList.displayName = "CommandList";
CommandEmpty.displayName = "CommandEmpty";
CommandGroup.displayName = "CommandGroup";
CommandItem.displayName = "CommandItem";
CommandShortcut.displayName = "CommandShortcut";
CommandSeparator.displayName = "CommandSeparator";

export {
	Command,
	CommandDialog,
	CommandInput,
	CommandList,
	CommandEmpty,
	CommandGroup,
	CommandItem,
	CommandShortcut,
	CommandSeparator,
};
