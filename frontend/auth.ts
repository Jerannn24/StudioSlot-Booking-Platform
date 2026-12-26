import NextAuth from "next-auth"; 
import Credentials from "next-auth/providers/credentials";

export const {handlers, auth, signIn, signOut } = NextAuth({
    providers: [
        Credentials({
            credentials: {
                email: { label: "Email", type: "email" },
                password: { label: "Password", type: "password" },
            },
            
            async authorize(credentials) {
                const res = await fetch(`${process.env.GO_API_URL}/auth/login`, {
                    method: "POST",
                    headers: { "Content-Type": "application/json" },
                    body: JSON.stringify({
                            email: credentials?.email,
                            password: credentials?.password,
                        }),
                    });

                if (!res.ok) {
                    return null
                }
                
                const user = await res.json();
                
                return {
                    id: user.id,
                    email: user.email,
                    appSessiontoken: user.appSessionToken,
                }
            },
        })
    ],
    
    session: {
        strategy: "jwt",
        maxAge: 24 * 60 * 60, 
    },

    callbacks: {
        async jwt({ token, user }) {
            if (user) {
                token.appSessionToken = (
                    user as typeof user & {
                    appSessionToken: string;
                }
            ).appSessionToken;
        }

        return token;
        },

        async session({ session }) {
        return session;
        },
    },
});