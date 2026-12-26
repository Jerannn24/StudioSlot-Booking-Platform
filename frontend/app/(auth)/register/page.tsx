import RegisterForm from "./_components/RegisterForm"

function RegisterPage() {
  return (
    <div>
        <main className="flex min-h-screen flex-col items-center justify-between p-24">
            <h1 className="text-2xl font-bold">Register</h1>
            <RegisterForm />
        </main>
    </div>
  )
}

export default RegisterPage