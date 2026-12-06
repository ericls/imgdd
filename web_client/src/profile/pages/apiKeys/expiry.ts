import React from "react";
import { useTranslation } from "react-i18next";

const HOUR = 60 * 60;
const DAY = 24 * HOUR;

// Choices for when a new key expires, in seconds; 0 for never. The server
// accepts 1 hour to 365 days.
export const KEY_EXPIRY_CHOICES = [
  0,
  DAY,
  7 * DAY,
  30 * DAY,
  90 * DAY,
  365 * DAY,
];

// Choices for how long images uploaded with a new key live, in seconds; 0
// to keep them. The server accepts 60 seconds to 365 days.
export const IMAGE_EXPIRY_CHOICES = [0, HOUR, DAY, 7 * DAY, 30 * DAY, 90 * DAY];

// durationParts splits seconds into the largest whole unit that fits.
export function durationParts(seconds: number): {
  unit: "days" | "hours" | "minutes";
  count: number;
} {
  if (seconds >= DAY && seconds % DAY === 0) {
    return { unit: "days", count: seconds / DAY };
  }
  if (seconds >= HOUR && seconds % HOUR === 0) {
    return { unit: "hours", count: seconds / HOUR };
  }
  return { unit: "minutes", count: Math.round(seconds / 60) };
}

export function useFormatDuration() {
  const { t } = useTranslation();
  return React.useCallback(
    (seconds: number) => {
      const { unit, count } = durationParts(seconds);
      return t(`profile.apiKeys.duration.${unit}`, { count });
    },
    [t],
  );
}
