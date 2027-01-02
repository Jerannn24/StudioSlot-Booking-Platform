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
        <div className="flex min-h-screen flex-col md:flex-row">

          <div className="min-h-75 md:min-h-screen md:w-1/2">
            <div
              className="relative flex h-full flex-col items-center justify-center
                         bg-cover bg-center text-white"
              style={{
                backgroundImage: "url('/images/studio-background.jpg')",
              }}
            >
              <div className="absolute inset-0 bg-black/50" />

              <div className="relative z-10 text-center">
                <h1 className="mb-4 text-4xl font-bold">
                  Welcome to StudioSlot
                </h1>

                <p className="text-lg text-gray-200">
                  Please log in or register to continue.
                </p>
              </div>
            </div>
          </div>

          <div className="flex flex-1 items-center justify-center p-6 md:min-h-screen md:w-1/2">
            {children}
          </div>

        </div>

        <Toaster position="top-right" richColors />
      </AuthContent>
    </Suspense>
  );
}