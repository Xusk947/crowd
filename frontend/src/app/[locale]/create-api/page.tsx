"use client"

import CreateApiForm from "../_components/create-api-form"

export default function CreateApiPage() {
    return (
        <div className="container mx-auto py-10">
            <div className="text-center mb-8">
                <h1 className="text-4xl font-bold mb-3">Create New API</h1>
                <p className="text-muted-foreground text-lg">
                    Import from Swagger or create manually - all in one place
                </p>
            </div>
            <CreateApiForm />
        </div>
    )
}
