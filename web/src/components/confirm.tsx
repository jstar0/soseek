import { useEffect, useState, type ReactNode } from "react";
import { Problem } from "@/components/bits";
import { AlertDialog, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogTitle } from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import type { APIError } from "@/lib/api";
import { t } from "@/lib/i18n";

export function Confirm({ open, close, title, action, destructive, run, children }: { open: boolean; close: () => void; title: string; action: string; destructive?: boolean; run: () => Promise<void>; children: ReactNode }) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<APIError | null>(null);
  useEffect(() => setError(null), [open]);
  return (
    <AlertDialog open={open} onOpenChange={(next) => !next && !busy && close()}>
      <AlertDialogContent className="sm:max-w-md">
        <AlertDialogTitle>{title}</AlertDialogTitle>
        <AlertDialogDescription>{children}</AlertDialogDescription>
        {error && <Problem error={error} />}
        <AlertDialogFooter>
          <AlertDialogCancel disabled={busy}>{t("Cancel", "取消")}</AlertDialogCancel>
          <Button
            variant={destructive ? "destructive" : "default"}
            disabled={busy}
            onClick={async () => {
              setBusy(true);
              setError(null);
              try {
                await run();
                close();
              } catch (e) {
                setError(e as APIError);
              } finally {
                setBusy(false);
              }
            }}
          >
            {action}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
