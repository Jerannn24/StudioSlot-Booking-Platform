import LogoutButton from "./(protected)/_components/LogoutButton";
import StudioList from "@/components/studio/StudioList";
import { auth } from "@/auth";
import { Suspense } from "react";
import NavbarServer from "@/components/ui/navbarserver";

export default async function DashboardPage() {

  return (
    <main className="min-h-screen">
      <Suspense fallback={<p>Loading navbar...</p>}>
        <NavbarServer />
      </Suspense>

      <div
        className="relative flex min-h-screen w-full flex-col items-center justify-center
                   bg-cover bg-center text-white"
        style={{
          backgroundImage: "url('/images/studio-background.jpg')",
        }}
      >
        <div className="absolute inset-0 bg-black/70" />

        <div className="relative z-10 w-full text-center px-4">
          <h1 className="text-3xl font-bold">
            Welcome to StudioSlot
          </h1>

          <h2 className="text-xl font-semibold">
            Rent your studio space using our platform
          </h2>

          <div className="mx-auto mt-4 w-full max-w-2xl rounded-2xl bg-white p-4 text-lg text-black shadow-lg">
          </div>
        </div>
      </div>
      <div className="flex min-h-screen w-full flex-col items-center justify-center">
        <h1 className="mb-4 text-3xl font-bold">
          Available Studios
        </h1>
        <p className="mb-8 text-lg text-gray-700">
          Browse and book your preferred studio space.
        </p>
        <Suspense fallback={<p>Loading studios...</p>}>
          <StudioList />
        </Suspense>
      </div>

      <div className="fixed bottom-4 right-4 z-10">
        <LogoutButton />
      </div>
    </main>
  );
}