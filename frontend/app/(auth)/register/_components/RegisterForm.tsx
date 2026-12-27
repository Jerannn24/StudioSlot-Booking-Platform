"use client";

import React, { useState } from "react";
import { useRouter } from "next/navigation";

import { Field, FieldDescription, FieldGroup, FieldLabel, FieldLegend, FieldSet } from "@/components/ui/field";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { toast } from "sonner";

function RegisterForm() {
  const router = useRouter();

  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();

    setLoading(true);

    try {
      const response = await fetch("/api/register", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          email,
          password,
        }),
      });

      const data = await response.json();

      if (!response.ok) {
        toast.error("Registration failed", {
          description: data.message || "Please try again.",
        });
        return;
      }

      toast.success("Registration successful!", {
        description: "Your account has been created.",
      });

      router.push("/login");
    } catch {
      toast.error("Something went wrong", {
        description: "Please try again later.",
      });
    } finally {
      setLoading(false);
    }
  }

 return (
    <div className="w-full max-w-md shadow-lg rounded-lg p-8 bg-white dark:bg-gray-800">
      <form className="flex flex-col gap-4" onSubmit={handleSubmit}>
        <FieldGroup>
          <FieldSet>
            <FieldLegend className="text-lg font-medium">Register</FieldLegend>
            <FieldGroup>
              <Field>
                <FieldLabel htmlFor="email">Email</FieldLabel>
                <Input
                  type="email"
                  id="email"
                  placeholder="example@gmail.com"
                  required
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  
                />
              </Field>
              <Field>
                <FieldLabel htmlFor="password">Password</FieldLabel>
                <Input
                  type="password"
                  id="password"
                  placeholder="Password"
                  required
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                />
                <FieldDescription> Password must be at least 8 characters long.</FieldDescription>
              </Field>
            </FieldGroup>
          </FieldSet>
          <Field>
            <Button type="submit" disabled={loading}>
              {loading ? "Registering..." : "Register"}
            </Button>
          
          </Field>
        </FieldGroup>
      </form>
      <FieldGroup>
        <Field>
          <p className="text-sm text-muted-foreground">
            Already have an account?{" "}
            <a href="/login" className="text-primary underline">
              Login here
            </a>
          </p>
        </Field>
      </FieldGroup>
    </div>
  );
}

export default RegisterForm;