"use client";

import React, { useState } from "react";
import { signOut } from "next-auth/react";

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
    <button onClick={handleLogout} disabled={loading}>
      {loading ? "Logging out..." : "Logout"}
    </button>
  );
}

export default LogoutButton;