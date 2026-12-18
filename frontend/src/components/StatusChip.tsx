import type { SaleStatus } from "../api/types";

const labels: Record<SaleStatus, string> = {
  completed: "Completed",
  partially_refunded: "Partially refunded",
  refunded: "Refunded",
};

export default function StatusChip({ status }: { status: SaleStatus }) {
  const cls = status === "completed" ? "status-completed" : status === "refunded" ? "status-refunded" : "status-partial";
  return <span className={`chip ${cls}`}>{labels[status]}</span>;
}
