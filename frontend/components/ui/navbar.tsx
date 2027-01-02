'use client'

import Link from "next/link"
import Image from "next/image"
import { Button } from "./button"

import {
    NavigationMenu,
    NavigationMenuContent,
    NavigationMenuItem,
    NavigationMenuLink,
    NavigationMenuList,
    NavigationMenuTrigger,
} from "@/components/ui/navigation-menu"

import LogoutButton from "@/app/(protected)/_components/LogoutButton"

type NavbarProps = {
    user: {
        id: string;
        email: string;
    } | null;
}

function Navbar({ user }: NavbarProps) {
    return (
        <nav className="fixed top-5 left-1/2 z-50 grid w-[90%] max-w-4xl -translate-x-1/2 grid-cols-3 items-center rounded-xl bg-white px-4 shadow-lg">

            <div className="justify-self-start">
                <Link href="/">
                    <Image
                        src="/images/logo.png"
                        alt="StudioSlot Logo"
                        width={100}
                        height={100}
                    />
                </Link>
            </div>

            <div className="flex justify-self-center">
                <Button variant="link">
                    <Link href="/">Home</Link>
                </Button>

                <Button variant="link">
                    <Link href="/dashboard">Studio</Link>
                </Button>
            </div>

            <div className="justify-self-end">
                {user ? (
                    <NavigationMenu>
                        <NavigationMenuList>
                            <NavigationMenuItem>
                                <NavigationMenuTrigger>
                                    Profile
                                </NavigationMenuTrigger>

                                <NavigationMenuContent>
                                    <ul className="flex w-40 flex-col gap-1 p-2">
                                        <li>
                                            <NavigationMenuLink href="/profile">
                                                My Profile
                                            </NavigationMenuLink>
                                        </li>

                                        <li>
                                            <LogoutButton />
                                        </li>
                                    </ul>
                                </NavigationMenuContent>
                            </NavigationMenuItem>
                        </NavigationMenuList>
                    </NavigationMenu>
                ) : (
                    <Button>
                        <Link href="/login">Login</Link>
                    </Button>
                )}
            </div>

        </nav>
    )
}

export default Navbar