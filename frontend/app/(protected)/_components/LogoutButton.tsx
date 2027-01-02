"use client";

import React, { useState } from "react";
import { signOut } from "next-auth/react";
import { Button } from "@/components/ui/button";

function LogoutButton() {
  const [loading, setLoading] = useState(false);

  async function handleLogout() {
    setLoading(true);

    try {
      await fetch("/auth/logout", {
        method: "POST",
      });
    } finally {
      await signOut({
        redirectTo: "/login",
      });
    }
  }

  return (
    <Button onClick={handleLogout} disabled={loading} variant="default" className="hover:cursor-pointer">
      {loading ? "Logging out..." : "Logout"}
    </Button>
  );
}

export default LogoutButton;