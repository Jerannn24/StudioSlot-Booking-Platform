import LoginForm from "./_components/LoginForm"

function LoginPage() {
  return (
    <div>
        <main className="flex min-h-screen flex-col items-center justify-between p-24">
            <h1 className="text-2xl font-bold">Login</h1>
            <LoginForm />
        </main>
    </div>
  )
}

export default LoginPage