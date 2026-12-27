import { Suspense } from "react";
import AuthContent from "./_components/AuthContent";
import { Toaster } from "sonner";

export default function ProtectedLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <Suspense fallback={<p>Loading...</p>}>
      <AuthContent>
        {children}
        <Toaster position="top-right" richColors />
      </AuthContent>
    </Suspense>
  );
}