import * as React from "react";
import { toast as sonnerToast, Toaster as Sonner } from "sonner";
import { Info, Check, AlertCircle, AlertTriangle, Loader2, XIcon } from "lucide-react";
import type { LucideIcon } from "lucide-react";

import { Button } from "@/components/cone-labs/button";
import { Spinner } from "@/components/cone-labs/spinner";
import { springCss } from "@/lib/motion";
import { useApp } from "@/lib/store";
import { cn } from "@/lib/utils";

export type ToastType = "success" | "info" | "warning" | "error" | "promise";

export interface ToastButton {
  label: React.ReactNode;
  onClick: () => void;
}

export interface ToastOptions<TData = unknown> {
  type?: ToastType;
  title?: React.ReactNode;
  description?: React.ReactNode;
  button?: ToastButton;
  promise?: Promise<TData>;
  loading?: React.ReactNode;
  success?: React.ReactNode;
  error?: React.ReactNode;
  toastId?: string;
  duration?: number;
}

interface ToastTypeConfig {
  icon: LucideIcon;
  bgColor: string;
  iconColor: string;
  useSpinner?: boolean;
}

const TOAST_TYPES: Record<ToastType, ToastTypeConfig> = {
  success: {
    icon: Check,
    bgColor: "bg-success/20",
    iconColor: "text-success",
  },
  info: {
    icon: Info,
    bgColor: "bg-info/20",
    iconColor: "text-info",
  },
  warning: {
    icon: AlertTriangle,
    bgColor: "bg-warning/20",
    iconColor: "text-warning",
  },
  error: {
    icon: AlertCircle,
    bgColor: "bg-destructive/20",
    iconColor: "text-destructive",
  },
  promise: {
    icon: Loader2,
    bgColor: "",
    iconColor: "text-muted-foreground",
    useSpinner: true,
  },
};

// Custom toasts render unstyled, so sonner's toaster width is only the cap the toast sizes within;
// it matches the widest toast (sm:max-w-md) so nothing overflows the viewport edge.
const toasterStyle: React.CSSProperties & Record<`--${string}`, string | number | undefined> = {
  "--normal-bg": "var(--popover)",
  "--normal-text": "var(--popover-foreground)",
  "--normal-border": "var(--border)",
  "--width": "28rem",
};

export function Toaster({
  besideBubble = false,
  className,
  ...props
}: React.ComponentProps<typeof Sonner> & { besideBubble?: boolean }) {
  const scheme = useApp((s) => s.scheme);
  return (
    <Sonner
      theme={scheme}
      position={besideBubble ? "top-right" : "bottom-right"}
      offset={besideBubble ? { top: 64 } : undefined}
      visibleToasts={3}
      className={cn("toaster group", className)}
      style={toasterStyle}
      {...props}
    />
  );
}

type PromiseStatus = "loading" | "success" | "error";

interface ToastInstance {
  id: string | number;
  bounce: () => void;
}

interface PromiseStateEntry {
  state: PromiseStatus;
  result: unknown;
}

interface ToastBounceDetail {
  toastId: string;
}

interface PromiseStateUpdateDetail {
  toastId: string;
  state: PromiseStatus;
  result: unknown;
}

function isToastBounceDetail(detail: unknown): detail is ToastBounceDetail {
  return (
    typeof detail === "object" &&
    detail !== null &&
    "toastId" in detail &&
    typeof detail.toastId === "string"
  );
}

function isPromiseStateUpdateDetail(detail: unknown): detail is PromiseStateUpdateDetail {
  return (
    typeof detail === "object" &&
    detail !== null &&
    "toastId" in detail &&
    typeof detail.toastId === "string" &&
    "state" in detail &&
    (detail.state === "loading" || detail.state === "success" || detail.state === "error") &&
    "result" in detail
  );
}

const ERROR_TITLE = "Unable to finish that";
const ERROR_RECOVERY = "Check your connection and try again.";

function getErrorMessage(err: unknown): string {
  if (err instanceof Error) {
    return err.message || ERROR_RECOVERY;
  }
  if (
    typeof err === "object" &&
    err !== null &&
    "message" in err &&
    typeof err.message === "string"
  ) {
    return err.message || ERROR_RECOVERY;
  }
  return ERROR_RECOVERY;
}

const toastInstances = new Map<string, ToastInstance>();
const promiseStates = new Map<string, PromiseStateEntry>();

function trackToast(id: string, sonnerId: string | number) {
  toastInstances.set(id, {
    id: sonnerId,
    bounce: () => {
      window.dispatchEvent(
        new CustomEvent<ToastBounceDetail>("toast-bounce", { detail: { toastId: id } }),
      );
    },
  });
}

// A toast is forgotten when it actually leaves the screen, so a repeat bounces only a toast that is still visible.
function forgetToast(id: string) {
  toastInstances.delete(id);
  promiseStates.delete(id);
}

/** Shows a custom toast. Repeating a `toastId` that is still on screen bounces it instead of stacking a copy. */
function showToast<TData = unknown>(toastConfig: ToastOptions<TData> = {}): string | number {
  const {
    type = "info",
    title,
    description,
    button,
    promise,
    loading,
    success,
    error,
    toastId,
    duration = 5500,
  } = toastConfig;

  const id = toastId || `${type}-${Date.now()}-${Math.random()}`;
  // Errors and toasts with an action stay until the person dismisses them; a timer would take them away
  // before keyboard and screen-reader users reach them.
  const persistent = type === "error" || button !== undefined;
  const lifecycle = { onDismiss: () => forgetToast(id), onAutoClose: () => forgetToast(id) };

  const existingToast = toastInstances.get(id);
  if (existingToast) {
    existingToast.bounce();
    return existingToast.id;
  }

  if (type === "promise" && promise) {
    if (!promiseStates.has(id)) {
      promiseStates.set(id, { state: "loading", result: null });

      promise
        .then((data) => {
          const currentState = promiseStates.get(id);
          if (currentState) {
            currentState.state = "success";
            currentState.result = data;
            window.dispatchEvent(
              new CustomEvent<PromiseStateUpdateDetail>("promise-state-update", {
                detail: { toastId: id, state: "success", result: data },
              }),
            );
            // The toast stays open while loading; a plain success then closes on the usual timer.
            if (!button) {
              setTimeout(() => sonnerToast.dismiss(promiseToastId), duration);
            }
          }
        })
        .catch((error_: unknown) => {
          const currentState = promiseStates.get(id);
          if (currentState) {
            currentState.state = "error";
            currentState.result = error_;
            window.dispatchEvent(
              new CustomEvent<PromiseStateUpdateDetail>("promise-state-update", {
                detail: { toastId: id, state: "error", result: error_ },
              }),
            );
          }
        });
    }

    const promiseToastId = sonnerToast.custom(
      (sonnerId) => (
        <PromiseToast
          id={sonnerId}
          toastId={id}
          loading={loading || "Loading…"}
          success={success || "Done"}
          error={error || ERROR_TITLE}
          button={button}
        />
      ),
      { duration: Infinity, ...lifecycle },
    );

    trackToast(id, promiseToastId);
    return promiseToastId;
  }

  const regularToastId = sonnerToast.custom(
    (sonnerId) => (
      <Toast
        id={sonnerId}
        toastId={id}
        type={type}
        title={title}
        description={description}
        button={button}
      />
    ),
    { duration: persistent ? Infinity : duration, ...lifecycle },
  );

  trackToast(id, regularToastId);
  return regularToastId;
}

// Factory shorthand: the same message and description share one toast id, so a repeated call bounces the visible toast.
function shorthand(type: "success" | "error" | "info", title: string, description?: string) {
  return showToast({ type, title, description, toastId: `${type}:${title}:${description ?? ""}` });
}

export const toast = Object.assign(showToast, {
  success: (message: string) => shorthand("success", message),
  error: (message: string, description?: string) => shorthand("error", message, description),
  info: (message: string) => shorthand("info", message),
});

interface PromiseToastProps {
  id: string | number;
  toastId: string;
  loading: React.ReactNode;
  success: React.ReactNode;
  error: React.ReactNode;
  button?: ToastButton;
}

/** Pulses the toast when the same toast is requested again; a repeat restarts from the current scale. */
function useToastBounce(toastId: string | undefined) {
  const ref = React.useRef<HTMLDivElement>(null);

  React.useEffect(() => {
    let animation: Animation | undefined;

    const handleBounce = (event: Event) => {
      const element = ref.current;
      if (
        !element ||
        !(event instanceof CustomEvent) ||
        !isToastBounceDetail(event.detail) ||
        event.detail.toastId !== toastId
      ) {
        return;
      }
      if (
        typeof element.animate !== "function" ||
        window.matchMedia("(prefers-reduced-motion: reduce)").matches
      ) {
        return;
      }
      const from = getComputedStyle(element).transform;
      // Swell on the effects spring, settle back on the spatial spring, which overshoots slightly.
      const swell = springCss("effects-fast");
      const settle = springCss("spatial-fast");
      animation?.cancel();
      animation = element.animate(
        [
          { transform: from === "none" ? "scale(1)" : from, easing: swell.easing },
          {
            transform: "scale(1.05)",
            offset: swell.duration / (swell.duration + settle.duration),
            easing: settle.easing,
          },
          { transform: "scale(1)" },
        ],
        { duration: swell.duration + settle.duration },
      );
    };

    window.addEventListener("toast-bounce", handleBounce);
    return () => {
      window.removeEventListener("toast-bounce", handleBounce);
      animation?.cancel();
    };
  }, [toastId]);

  return ref;
}

/** Promise toast component that handles promise state */
function PromiseToast(props: PromiseToastProps) {
  const { id, toastId, loading, success, error, button } = props;
  // Start from the state the promise has already reached, if any; later changes arrive as events below.
  const [initial] = React.useState(() => promiseStates.get(toastId));
  const [state, setState] = React.useState<PromiseStatus>(initial?.state ?? "loading");
  const [result, setResult] = React.useState<unknown>(initial?.result ?? null);
  const bounceRef = useToastBounce(toastId);

  React.useEffect(() => {
    const handleStateUpdate = (event: Event) => {
      if (
        event instanceof CustomEvent &&
        isPromiseStateUpdateDetail(event.detail) &&
        event.detail.toastId === toastId
      ) {
        setState(event.detail.state);
        setResult(event.detail.result);
      }
    };

    window.addEventListener("promise-state-update", handleStateUpdate);
    return () => {
      window.removeEventListener("promise-state-update", handleStateUpdate);
    };
  }, [toastId]);

  const getToastConfig = (): {
    type: ToastType;
    title: React.ReactNode;
    description?: string;
  } => {
    switch (state) {
      case "success":
        return {
          type: "success",
          title: success,
          description: typeof result === "string" ? result : undefined,
        };
      case "error":
        return {
          type: "error",
          title: error,
          description: getErrorMessage(result),
        };
      case "loading":
      default:
        return {
          type: "promise",
          title: loading,
          description: undefined,
        };
    }
  };

  const toastConfig = getToastConfig();
  return (
    <div ref={bounceRef}>
      <Toast {...toastConfig} id={id} button={button} />
    </div>
  );
}

interface ToastProps {
  title?: React.ReactNode;
  description?: React.ReactNode;
  button?: ToastButton;
  id: string | number;
  toastId?: string;
  type?: ToastType;
}

/** A fully custom toast that still maintains the animations and interactions. */
function Toast(props: ToastProps) {
  const { title, description, button, id, toastId, type = "info" } = props;
  const toastType = TOAST_TYPES[type] || TOAST_TYPES.info;
  const IconComponent = toastType.icon;
  const bounceRef = useToastBounce(toastId);

  return (
    <div
      ref={bounceRef}
      className={cn(
        "bg-muted z-50 grid w-full gap-4 rounded-2xl border p-1 font-sans shadow-lg sm:min-w-md sm:max-w-md",
        !description && "sm:min-w-sm sm:max-w-sm",
      )}
    >
      <div
        className={cn(
          "bg-background relative grid w-full gap-4 rounded-xl bg-[repeating-linear-gradient(45deg,var(--background),var(--card)_3px,var(--muted)_3px,var(--muted)_6px)] p-6 px-6 shadow-lg",
          !description && "row-span-2",
        )}
      >
        <div className="absolute inset-0 rounded-lg bg-[linear-gradient(135deg,var(--background)_45%,transparent_100%)]" />
        <div className="relative flex flex-col gap-2 text-center sm:text-start">
          <div
            className={cn(
              "-mt-2 flex w-full items-start justify-between",
              !description && "-mt-3 -mb-2",
            )}
          >
            <div
              className={cn(
                "-ms-2 flex items-center justify-center gap-2.5",
                !description && "-mb-1",
              )}
            >
              <div
                className={cn(
                  "squircle-none flex items-center justify-center rounded-full p-1 shadow-md transition-[background-color,box-shadow] spring-effects-fast",
                  toastType.bgColor,
                  toastType.useSpinner && "shadow-none",
                )}
              >
                {toastType.useSpinner ? (
                  <Spinner
                    size="size-4"
                    aria-hidden="true"
                    className={cn(
                      "transition-colors spring-effects-fast",
                      toastType.iconColor,
                    )}
                  />
                ) : (
                  <IconComponent
                    aria-hidden="true"
                    className={cn(
                      "size-4 transition-colors spring-effects-fast",
                      toastType.iconColor,
                    )}
                  />
                )}
              </div>
              <h2
                className={cn(
                  "text-sm font-medium transition-colors spring-effects-fast",
                  description ? toastType.iconColor : "text-foreground",
                )}
              >
                {title}
              </h2>
            </div>
            <Button
              variant="ghost"
              size="icon-sm"
              className="squircle-none -me-3 rounded-full"
              aria-label="Dismiss notification"
              onClick={() => sonnerToast.dismiss(id)}
            >
              <XIcon />
            </Button>
          </div>

          {description && (
            <p className="text-muted-foreground text-xs text-pretty">{description}</p>
          )}
        </div>

        {button && !toastType.useSpinner && (
          <div className="relative flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
            <Button
              variant="raised"
              size="sm"
              className="-me-4 -mb-4"
              onClick={() => {
                button.onClick();
                sonnerToast.dismiss(id);
              }}
            >
              {button.label}
            </Button>
          </div>
        )}
      </div>
    </div>
  );
}

Toaster.displayName = "Toaster";
PromiseToast.displayName = "PromiseToast";
Toast.displayName = "Toast";
