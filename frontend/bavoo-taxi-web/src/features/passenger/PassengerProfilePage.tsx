import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Car, LogOut, Shield, Plus } from "lucide-react";
import { MobileShell } from "@/layouts/MobileShell";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/motion/tabs";
import { Switch } from "@/components/motion/switch";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/motion/select";
import { Input } from "@/components/motion/input";
import { Button } from "@/components/motion/button";
import { StatefulButton } from "@/components/motion/button/stateful";
import { toast } from "@/components/motion/animated-toast-stack";
import { apiFetch } from "@/services/api";
import { useAuth } from "@/stores/authStore";

interface Preferences {
  music_preference: string;
  temperature_preference: string;
  luggage_help: boolean;
  wheelchair_accessible: boolean;
  service_animal: boolean;
}

export function PassengerProfilePage() {
  const { user, logout } = useAuth();
  const qc = useQueryClient();
  const [prefs, setPrefs] = useState<Preferences>({
    music_preference: "no_preference",
    temperature_preference: "no_preference",
    luggage_help: false,
    wheelchair_accessible: false,
    service_animal: false,
  });
  const [contactName, setContactName] = useState("");
  const [contactPhone, setContactPhone] = useState("+989120000000");

  const { data: prefsData } = useQuery({
    queryKey: ["pax-prefs"],
    queryFn: () => apiFetch<Preferences>("/api/v1/passengers/me/preferences"),
  });

  useEffect(() => {
    if (prefsData) setPrefs(prefsData);
  }, [prefsData]);

  const { data: contactsData } = useQuery({
    queryKey: ["pax-contacts"],
    queryFn: () =>
      apiFetch<{
        emergency_contacts: { id: string; name: string; phone_e164: string; relationship: string }[];
      }>("/api/v1/passengers/me/emergency-contacts"),
  });

  const savePrefs = useMutation({
    mutationFn: () =>
      apiFetch("/api/v1/passengers/me/preferences", {
        method: "PUT",
        body: JSON.stringify(prefs),
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["pax-prefs"] });
      toast.success("Preferences saved");
    },
    onError: (e: any) => toast.error(e?.message || "Failed to save preferences"),
  });

  const addContact = useMutation({
    mutationFn: () =>
      apiFetch("/api/v1/passengers/me/emergency-contacts", {
        method: "POST",
        body: JSON.stringify({ name: contactName, phone_e164: contactPhone, relationship: "trusted_contact" }),
      }),
    onSuccess: () => {
      setContactName("");
      qc.invalidateQueries({ queryKey: ["pax-contacts"] });
      toast.success("Trusted contact added");
    },
    onError: (e: any) => toast.error(e?.message || "Could not add contact"),
  });

  return (
    <MobileShell mode="passenger" title="Profile & Settings">
      <div className="p-4 space-y-4">
        <div className="p-4 rounded-2xl border border-border bg-card space-y-1">
          <p className="font-semibold text-base">{user?.phone_e164}</p>
          <p className="text-xs text-muted-foreground">Account ID: {user?.account_id}</p>
          <div className="flex flex-wrap gap-1.5 pt-2">
            {(user?.roles ?? []).map((r) => (
              <span key={r} className="text-[11px] px-2 py-0.5 rounded-full bg-secondary font-medium">
                {r}
              </span>
            ))}
          </div>
        </div>

        <Tabs defaultValue="account" variant="segment">
          <TabsList className="w-full">
            <TabsTrigger value="account" className="flex-1">Account</TabsTrigger>
            <TabsTrigger value="prefs" className="flex-1">Preferences</TabsTrigger>
            <TabsTrigger value="safety" className="flex-1">Safety</TabsTrigger>
          </TabsList>

          <TabsContent value="account" className="pt-3 space-y-2">
            <Link
              to="/driver"
              className="flex items-center justify-between p-3.5 rounded-2xl border border-border bg-card text-sm font-medium hover:border-border-strong transition-colors"
            >
              <span className="flex items-center gap-2.5">
                <Car className="h-4 w-4" /> Switch to Driver Mode
              </span>
              <span className="text-xs text-muted-foreground">→</span>
            </Link>

            <Link
              to="/operations"
              className="flex items-center justify-between p-3.5 rounded-2xl border border-border bg-card text-sm font-medium hover:border-border-strong transition-colors"
            >
              <span className="flex items-center gap-2.5">
                <Shield className="h-4 w-4" /> Operations Workspace
              </span>
              <span className="text-xs text-muted-foreground">→</span>
            </Link>

            <Button
              variant="secondary"
              className="w-full h-11 rounded-xl text-destructive border border-destructive/30 justify-start"
              onClick={logout}
            >
              <LogOut className="h-4 w-4 mr-2" /> Sign Out
            </Button>
          </TabsContent>

          <TabsContent value="prefs" className="pt-3 space-y-4">
            <div className="rounded-2xl border border-border bg-card p-4 space-y-3">
              <div className="space-y-1">
                <span className="text-xs text-muted-foreground">Music Preference</span>
                <Select
                  value={prefs.music_preference}
                  onValueChange={(v) => setPrefs((p) => ({ ...p, music_preference: v }))}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="no_preference">No Preference</SelectItem>
                    <SelectItem value="quiet_ride">Quiet Ride</SelectItem>
                    <SelectItem value="soft_music">Soft Music</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div className="space-y-1">
                <span className="text-xs text-muted-foreground">Cabin Temperature</span>
                <Select
                  value={prefs.temperature_preference}
                  onValueChange={(v) => setPrefs((p) => ({ ...p, temperature_preference: v }))}
                >
                  <SelectTrigger className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="no_preference">No Preference</SelectItem>
                    <SelectItem value="cool">Cool AC</SelectItem>
                    <SelectItem value="warm">Warm</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div className="flex items-center justify-between pt-2 border-t border-border">
                <span className="text-xs font-medium">Luggage Assistance</span>
                <Switch
                  checked={prefs.luggage_help}
                  onCheckedChange={(c) => setPrefs((p) => ({ ...p, luggage_help: c }))}
                />
              </div>
              <div className="flex items-center justify-between">
                <span className="text-xs font-medium">Wheelchair Accessible</span>
                <Switch
                  checked={prefs.wheelchair_accessible}
                  onCheckedChange={(c) => setPrefs((p) => ({ ...p, wheelchair_accessible: c }))}
                />
              </div>
              <div className="flex items-center justify-between">
                <span className="text-xs font-medium">Service Animal</span>
                <Switch
                  checked={prefs.service_animal}
                  onCheckedChange={(c) => setPrefs((p) => ({ ...p, service_animal: c }))}
                />
              </div>

              <StatefulButton
                className="w-full h-10 rounded-xl mt-2"
                state={savePrefs.isPending ? "loading" : "idle"}
                onClick={() => savePrefs.mutate()}
              >
                Save Preferences
              </StatefulButton>
            </div>
          </TabsContent>

          <TabsContent value="safety" className="pt-3 space-y-3">
            <div className="rounded-2xl border border-border bg-card p-4 space-y-3">
              <p className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                Trusted Emergency Contacts
              </p>
              <Input label="Contact Name" value={contactName} onChange={setContactName} placeholder="Sara" />
              <Input
                label="Phone (E.164)"
                value={contactPhone}
                onChange={setContactPhone}
                placeholder="+989120000000"
              />
              <Button className="w-full h-10 rounded-xl" onClick={() => addContact.mutate()}>
                <Plus className="h-4 w-4 mr-1.5" /> Add Trusted Contact
              </Button>
            </div>

            {(contactsData?.emergency_contacts ?? []).map((c) => (
              <div key={c.id} className="p-3 rounded-xl border border-border bg-card flex justify-between text-xs">
                <span className="font-semibold">{c.name}</span>
                <span className="text-muted-foreground font-mono">{c.phone_e164}</span>
              </div>
            ))}
          </TabsContent>
        </Tabs>
      </div>
    </MobileShell>
  );
}
