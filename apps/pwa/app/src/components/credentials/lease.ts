export const leaseLengths = [
  { value: "900", label: "15 min" },
  { value: "3600", label: "1 hour" },
  { value: "14400", label: "4 hours" },
  { value: "86400", label: "1 day" },
];

export function lengthLabel(s: number) {
  return (
    leaseLengths.find((l) => Number(l.value) === s)?.label ?? (s ? `${Math.round(s / 60)} min` : "1 hour")
  );
}
