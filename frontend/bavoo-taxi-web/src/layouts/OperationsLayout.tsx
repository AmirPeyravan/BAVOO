import type { ReactNode } from "react";
import { Link } from "react-router-dom";
import { ArrowLeft } from "lucide-react";
import { BavooLogo } from "@/components/brand/BavooLogo";

export function OperationsLayout({ children }: { children: ReactNode }) {
  return (
    <div className="min-h-dvh w-full bg-background text-foreground">
      <header className="sticky top-0 z-20 border-b border-border bg-background/95 backdrop-blur px-6 h-14 flex items-center justify-between">
        <div className="flex items-center gap-3">
          <BavooLogo size={28} />
          <span className="font-semibold text-sm">Bavoo Operations Console</span>
        </div>
        <Link
          to="/passenger"
          className="inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground hover:text-foreground"
        >
          <ArrowLeft className="h-3.5 w-3.5" />
          Back to Taxi App
        </Link>
      </header>
      <main className="max-w-6xl mx-auto p-6">{children}</main>
    </div>
  );
}
