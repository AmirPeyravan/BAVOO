import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { ArrowRight, Phone, ShieldCheck } from "lucide-react";
import { OTPInput, type OTPStatus } from "@/components/motion/otp-input";
import { StatefulButton, type ButtonState } from "@/components/motion/button/stateful";
import { toast } from "@/components/motion/animated-toast-stack";
import { apiFetch, setTokens } from "@/services/api";
import { useAuth } from "@/stores/authStore";

export function LoginPage() {
  const navigate = useNavigate();
  const { refreshMe } = useAuth();
  const [step, setStep] = useState<"phone" | "otp">("phone");
  const [phone, setPhone] = useState("+15550101001");
  const [devOtp, setDevOtp] = useState<string | null>(null);
  const [otp, setOtp] = useState("");
  const [otpStatus, setOtpStatus] = useState<OTPStatus>("idle");
  const [btnState, setBtnState] = useState<ButtonState>("idle");

  const requestOtp = async (targetPhone = phone) => {
    setBtnState("loading");
    try {
      const res = await apiFetch<{ challenge_id: string; dev_otp?: string }>("/api/v1/identity/otp/request", {
        method: "POST",
        body: JSON.stringify({ phone_e164: targetPhone }),
      });
      setPhone(targetPhone);
      setDevOtp(res.dev_otp ?? null);
      setStep("otp");
      setBtnState("idle");
      toast.success("Verification code sent");
    } catch (err: any) {
      setBtnState("error");
      toast.error(err?.message || "Failed to send OTP");
      setTimeout(() => setBtnState("idle"), 1500);
    }
  };

  const verifyOtp = async (code: string) => {
    setBtnState("loading");
    try {
      const res = await apiFetch<{
        access_token: string;
        refresh_token: string;
        roles: string[];
      }>("/api/v1/identity/otp/verify", {
        method: "POST",
        body: JSON.stringify({ phone_e164: phone, code }),
      });
      setTokens(res.access_token, res.refresh_token);
      setOtpStatus("success");
      setBtnState("success");
      await refreshMe();
      toast.success("Signed in to Bavoo Taxi");
      if (res.roles.includes("driver") && phone === "+15550109999") {
        navigate("/driver");
      } else {
        navigate("/passenger");
      }
    } catch (err: any) {
      setOtpStatus("error");
      setBtnState("error");
      toast.error(err?.message || "Invalid verification code");
      setTimeout(() => {
        setBtnState("idle");
        setOtpStatus("idle");
      }, 1500);
    }
  };

  return (
    <div className="min-h-dvh w-full bg-neutral-100 flex justify-center">
      <div className="w-full max-w-[430px] min-h-dvh bg-background text-foreground shadow-xl border-x border-border flex flex-col justify-between p-6">
        <div className="pt-8 space-y-6">
          <div className="flex items-center gap-2.5">
            <div className="h-10 w-10 rounded-xl bg-foreground text-background flex items-center justify-center font-bold text-lg">
              B
            </div>
            <div>
              <h1 className="text-xl font-bold tracking-tight">Bavoo Taxi</h1>
              <p className="text-xs text-muted-foreground">Fast, reliable city rides</p>
            </div>
          </div>

          {step === "phone" ? (
            <div className="space-y-4 pt-4">
              <div>
                <h2 className="text-lg font-semibold">Sign in with your phone</h2>
                <p className="text-sm text-muted-foreground mt-1">
                  We&apos;ll send a 6-digit verification code to confirm your identity.
                </p>
              </div>

              <label className="block space-y-1.5">
                <span className="text-xs font-medium text-muted-foreground">Phone number (E.164)</span>
                <div className="relative">
                  <Phone className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
                  <input
                    type="tel"
                    value={phone}
                    onChange={(e) => setPhone(e.target.value)}
                    placeholder="+15550101001"
                    className="w-full h-12 pl-10 pr-4 rounded-xl border border-border-strong bg-card text-sm focus:outline-none focus:ring-2 focus:ring-foreground/20"
                  />
                </div>
              </label>

              <StatefulButton
                className="w-full h-12 rounded-xl"
                state={btnState}
                icon={<ArrowRight className="h-4 w-4" />}
                onClick={() => requestOtp()}
              >
                Continue
              </StatefulButton>

              <div className="pt-4 border-t border-border space-y-2">
                <p className="text-[11px] uppercase tracking-wider text-muted-foreground font-medium">
                  Local Dev Quick Accounts
                </p>
                <div className="grid grid-cols-2 gap-2">
                  <button
                    type="button"
                    onClick={() => requestOtp("+15550101001")}
                    className="px-3 py-2 rounded-lg border border-border bg-card text-xs font-medium hover:bg-neutral-100 transition-colors text-left"
                  >
                    Passenger
                    <span className="block text-[10px] text-muted-foreground">+15550101001</span>
                  </button>
                  <button
                    type="button"
                    onClick={() => requestOtp("+15550109999")}
                    className="px-3 py-2 rounded-lg border border-border bg-card text-xs font-medium hover:bg-neutral-100 transition-colors text-left"
                  >
                    Demo Driver
                    <span className="block text-[10px] text-muted-foreground">+15550109999</span>
                  </button>
                </div>
              </div>
            </div>
          ) : (
            <div className="space-y-5 pt-4">
              <div>
                <h2 className="text-lg font-semibold">Enter verification code</h2>
                <p className="text-sm text-muted-foreground mt-1">
                  Sent to <span className="font-medium text-foreground">{phone}</span>
                </p>
              </div>

              {devOtp && (
                <div className="flex items-center justify-between px-3 py-2 rounded-xl bg-amber-500/10 border border-amber-500/20 text-xs">
                  <span>
                    Dev OTP: <strong className="font-mono">{devOtp}</strong>
                  </span>
                  <button
                    type="button"
                    onClick={() => {
                      setOtp(devOtp);
                      verifyOtp(devOtp);
                    }}
                    className="font-semibold underline"
                  >
                    Auto-fill &amp; Verify
                  </button>
                </div>
              )}

              <div className="flex justify-center py-2">
                <OTPInput
                  value={otp}
                  status={otpStatus}
                  onChange={(v) => {
                    setOtp(v);
                    if (otpStatus !== "idle") setOtpStatus("idle");
                  }}
                  onComplete={(v) => verifyOtp(v)}
                  autoFocus
                />
              </div>

              <StatefulButton
                className="w-full h-12 rounded-xl"
                state={btnState}
                onClick={() => verifyOtp(otp)}
              >
                Verify &amp; Sign In
              </StatefulButton>

              <button
                type="button"
                onClick={() => {
                  setStep("phone");
                  setOtp("");
                }}
                className="w-full text-center text-xs text-muted-foreground hover:text-foreground"
              >
                Use a different phone number
              </button>
            </div>
          )}
        </div>

        <div className="flex items-center justify-center gap-1.5 text-[11px] text-muted-foreground pb-2">
          <ShieldCheck className="h-3.5 w-3.5" />
          <span>Secured by Bavoo Identity</span>
        </div>
      </div>
    </div>
  );
}
