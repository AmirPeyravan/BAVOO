import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { OperationsLayout } from "@/layouts/OperationsLayout";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/motion/tabs";
import { Table, type TableColumn } from "@/components/motion/table";
import { Button } from "@/components/motion/button";
import { toast } from "@/components/motion/animated-toast-stack";
import { apiFetch } from "@/services/api";

interface DriverApp {
  application_id: string;
  full_name: string;
  phone_e164: string;
  onboarding_status: string;
  status: string;
}

interface SupportTicket {
  id: string;
  reporter_account_id: string;
  category: string;
  status: string;
  subject: string;
  created_at: string;
}

interface SafetyIncident {
  id: string;
  reporter_account_id: string;
  severity: string;
  status: string;
  summary: string;
  created_at: string;
}

export function OperationsDashboardPage() {
  const qc = useQueryClient();

  const { data: apps, error: appsErr } = useQuery({
    queryKey: ["ops-driver-apps"],
    queryFn: () => apiFetch<{ applications: DriverApp[] }>("/api/v1/drivers/applications"),
    retry: false,
  });

  const { data: tickets } = useQuery({
    queryKey: ["ops-tickets"],
    queryFn: () => apiFetch<{ tickets: SupportTicket[] }>("/api/v1/operations/tickets"),
    retry: false,
  });

  const { data: incidents } = useQuery({
    queryKey: ["ops-incidents"],
    queryFn: () => apiFetch<{ incidents: SafetyIncident[] }>("/api/v1/operations/safety-incidents"),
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

  const appCols: TableColumn<DriverApp>[] = [
    { key: "full_name", header: "Driver", sortable: true },
    { key: "phone_e164", header: "Phone" },
    { key: "onboarding_status", header: "Status", sortable: true },
    {
      key: "application_id",
      header: "Actions",
      align: "right",
      cell: (a) => (
        <div className="flex justify-end gap-2">
          {a.onboarding_status !== "APPROVED" && (
            <Button size="sm" onClick={() => decide.mutate({ id: a.application_id, decision: "APPROVED" })}>
              Approve
            </Button>
          )}
          {a.onboarding_status !== "REJECTED" && (
            <Button
              size="sm"
              variant="secondary"
              onClick={() => decide.mutate({ id: a.application_id, decision: "REJECTED" })}
            >
              Reject
            </Button>
          )}
        </div>
      ),
    },
  ];

  const ticketCols: TableColumn<SupportTicket>[] = [
    { key: "subject", header: "Subject", sortable: true },
    { key: "category", header: "Category" },
    { key: "status", header: "Status", sortable: true },
    {
      key: "created_at",
      header: "Created",
      cell: (t) => new Date(t.created_at).toLocaleString(),
    },
  ];

  const incidentCols: TableColumn<SafetyIncident>[] = [
    { key: "summary", header: "Summary" },
    { key: "severity", header: "Severity", sortable: true },
    { key: "status", header: "Status", sortable: true },
    {
      key: "created_at",
      header: "Reported",
      cell: (i) => new Date(i.created_at).toLocaleString(),
    },
  ];

  return (
    <OperationsLayout>
      <div className="space-y-6">
        <div>
          <h1 className="text-xl font-bold tracking-tight">Operations &amp; Governance</h1>
          <p className="text-sm text-muted-foreground">
            Role-gated workspace for onboarding, support tickets, and safety incidents.
          </p>
        </div>

        <Tabs defaultValue="onboarding" variant="pill">
          <TabsList>
            <TabsTrigger value="onboarding">Driver Onboarding</TabsTrigger>
            <TabsTrigger value="tickets">Support Tickets</TabsTrigger>
            <TabsTrigger value="incidents">Safety Incidents</TabsTrigger>
          </TabsList>

          <TabsContent value="onboarding" className="pt-4">
            {appsErr ? (
              <div className="p-4 rounded-xl border border-destructive/30 bg-destructive/5 text-sm text-destructive">
                Access restricted: requires <code>driver.onboarding:review</code> permission.
              </div>
            ) : (
              <Table
                data={apps?.applications ?? []}
                columns={appCols}
                getRowId={(r) => r.application_id}
              />
            )}
          </TabsContent>

          <TabsContent value="tickets" className="pt-4">
            <Table
              data={tickets?.tickets ?? []}
              columns={ticketCols}
              getRowId={(r) => r.id}
            />
          </TabsContent>

          <TabsContent value="incidents" className="pt-4">
            <Table
              data={incidents?.incidents ?? []}
              columns={incidentCols}
              getRowId={(r) => r.id}
            />
          </TabsContent>
        </Tabs>
      </div>
    </OperationsLayout>
  );
}
