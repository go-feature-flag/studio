import type { ComponentProps } from "react";
import goffLogo from "@/assets/gofeatureflag.svg";
import { cn } from "@/lib/utils";

// Product name, not translated.
const BRAND = "GO Feature Flag";

// Percent stops keep the stripe count constant at any size; -45deg draws "/" lines.
const stripes =
  "repeating-linear-gradient(-45deg, #111 0 3%, #4a4a4a 3% 3.5%)";

type GoffLogoProps = ComponentProps<"div"> & {
  withText?: boolean;
  withCircle?: boolean;
  textClassName?: string;
};

export function GoffLogo({
  className,
  style,
  withText,
  withCircle = true,
  textClassName,
  ...props
}: GoffLogoProps) {
  const badge = (
    <div
      className={cn(
        "grid aspect-square shrink-0 place-items-center",
        withCircle && "overflow-hidden rounded-full",
        className,
      )}
      style={withCircle ? { background: stripes, ...style } : style}
      {...props}
    >
      {/* With the text visible, the image is decorative so the name isn't read twice. */}
      <img
        src={goffLogo}
        alt={withText ? "" : BRAND}
        className={cn("h-auto", withCircle ? "w-[81%]" : "w-full")}
      />
    </div>
  );
  if (!withText) return badge;
  return (
    <div className="flex items-center gap-3">
      {badge}
      <span
        className={cn(
          "text-base font-semibold tracking-tighter text-foreground md:text-2xl",
          textClassName,
        )}
      >
        {BRAND}
      </span>
    </div>
  );
}

GoffLogo.displayName = "GoffLogo";
