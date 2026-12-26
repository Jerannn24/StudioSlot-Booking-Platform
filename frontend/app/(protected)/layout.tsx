import { Suspense } from "react";
import ProtectedContent from "./_components/ProtectedContent";

export default function ProtectedLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <Suspense fallback={<p>Loading...</p>}>
      <ProtectedContent>{children}</ProtectedContent>
    </Suspense>
  );
}