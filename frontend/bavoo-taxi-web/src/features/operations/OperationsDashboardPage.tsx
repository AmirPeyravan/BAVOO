import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { OperationsLayout } from "@/layouts/OperationsLayout";
import { toast } from "@/components/motion/animated-toast-stack";
import { apiFetch } from "@/services/api";

export function OperationsDashboardPage() {
  const qc = useQueryClient();
  const { data: apps, error } = useQuery({
    queryKey: ["ops-driver-apps"],
    queryFn: () =>
      apiFetch<{
        applications: {
          application_id: string;
          full_name: string;
          phone_e164: string;
          onboarding_status: string;
          status: string;
        }[];
      }>("/api/v1/drivers/applications"),
    retry: false,
  });

  const decide = useMutation({
    mutationFn: ({ id, decision }: { id: string; decision: "APPROVED" | "REJECTED" }) =>
      apiFetch(`/api/v1/drivers/applications/${id}/decision`, {
        method: "POST",
        body: JSON.stringify({ decision, notes: "Reviewed in Operations Console" }),
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["ops-driver-apps"] });
      toast.success("Driver application updated");
    },
    onError: (e: any) => toast.error(e?.message || "Action failed"),
  });

  return (
    <OperationsLayout>
      <div className="space-y-6">
        <div>
          <h1 className="text-xl font-bold tracking-tight">Driver Onboarding &amp; Operations</h1>
          <p className="text-sm text-muted-foreground">
            Requires <code>driver_onboarding_agent</code> or <code>super_admin</code> role.
          </p>
        </div>

        {error ? (
          <div className="p-4 rounded-xl border border-rose-500/30 bg-rose-500/5 text-sm text-rose-700">
            Access restricted: your current account does not hold the <code>driver.onboarding:review</code> permission.
          </div>
        ) : (
          <div className="rounded-2xl border border-border bg-card overflow-hidden">
            <table className="w-full text-sm text-left">
              <thead className="border-b border-border bg-neutral-50 text-xs text-muted-foreground">
                <tr>
                  <th className="px-4 py-3 font-medium">Driver</th>
                  <th className="px-4 py-3 font-medium">Phone</th>
                  <th className="px-4 py-3 font-medium">Status</th>
                  <th className="px-4 py-3 font-medium text-right">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border">
                {(apps?.applications ?? []).map((a) => (
                  <tr key={a.application_id}>
                    <td className="px-4 py-3 font-medium">{a.full_name}</td>
                    <td className="px-4 py-3 text-muted-foreground">{a.phone_e164}</td>
                    <td className="px-4 py-3">{a.onboarding_status}</td>
                    <td className="px-4 py-3 text-right space-x-2">
                      {a.onboarding_status !== "APPROVED" && (
                        <button
                          type="button"
                          onClick={() => decide.mutate({ id: a.application_id, decision: "APPROVED" })}
                          className="px-3 py-1 rounded-lg bg-emerald-600 text-white text-xs font-semibold"
                        >
                          Approve
                        </button>
                      )}
                      {a.onboarding_status !== "REJECTED" && (
                        <button
                          type="button"
                          onClick={() => decide.mutate({ id: a.application_id, decision: "REJECTED" })}
                          className="px-3 py-1 rounded-lg border border-border text-xs font-semibold"
                        >
                          Reject
                        </button>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </OperationsLayout>
  );
}
