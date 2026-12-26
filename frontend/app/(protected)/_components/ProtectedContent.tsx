import { auth } from "@/auth";
import { io } from "next/cache";
import { redirect } from "next/navigation";

export default async function ProtectedContent({
  children,
}: {
  children: React.ReactNode;
}) {
  await io();

  const session = await auth();

  if (!session) {
    redirect("/login");
  }

  return <>{children}</>;
}