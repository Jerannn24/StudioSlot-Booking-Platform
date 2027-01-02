import { Suspense } from "react";
import ProtectedContent from "./_components/ProtectedContent";
import Navbar from "@/components/ui/navbar";

export default function ProtectedLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <Suspense fallback={<p>Loading...</p>}>
      <ProtectedContent>
        <Navbar />
        {children}
      </ProtectedContent>
    </Suspense>
  );
}