import { auth } from "@/auth";
import LogoutButton from "./_components/LogoutButton";

export default async function DashboardPage() {
  return (
    <div>
      <main className="flex min-h-screen flex-col items-center justify-between p-24">
        <h1>Dashboard</h1>
        <LogoutButton />
      </main>
    </div>
  );
}