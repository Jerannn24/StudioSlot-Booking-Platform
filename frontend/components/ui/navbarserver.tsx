import { auth } from "@/auth";
import Navbar from "./navbar";

export default async function NavbarServer() {
  const session = await auth();

  const user = session?.user
    ? {
        id: session.user.id ?? "",
        email: session.user.email ?? "",
      }
    : null;

  return <Navbar user={user} />;
}