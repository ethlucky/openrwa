"use client"

import * as React from "react"
import { UploadCloud, X, FileText, CheckCircle2 } from "lucide-react"
import { cn } from "@/lib/utils"

interface FileUploadProps {
    value: File | null
    onChange: (file: File | null) => void
    accept?: string
    label?: string
    className?: string
}

export function FileUpload({ value, onChange, accept, label, className }: FileUploadProps) {
    const [isDragging, setIsDragging] = React.useState(false)
    const inputRef = React.useRef<HTMLInputElement>(null)

    const handleDragOver = (e: React.DragEvent) => {
        e.preventDefault()
        setIsDragging(true)
    }

    const handleDragLeave = (e: React.DragEvent) => {
        e.preventDefault()
        setIsDragging(false)
    }

    const handleDrop = (e: React.DragEvent) => {
        e.preventDefault()
        setIsDragging(false)

        if (e.dataTransfer.files && e.dataTransfer.files[0]) {
            onChange(e.dataTransfer.files[0])
        }
    }

    const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
        if (e.target.files && e.target.files[0]) {
            onChange(e.target.files[0])
        }
    }

    const handleRemove = (e: React.MouseEvent) => {
        e.stopPropagation()
        onChange(null)
        if (inputRef.current) {
            inputRef.current.value = ""
        }
    }

    return (
        <div className={cn("w-full", className)}>
            <div
                onClick={() => inputRef.current?.click()}
                onDragOver={handleDragOver}
                onDragLeave={handleDragLeave}
                onDrop={handleDrop}
                className={cn(
                    "relative flex flex-col items-center justify-center w-full h-32 rounded-lg border-2 border-dashed transition-colors cursor-pointer bg-muted/5 hover:bg-muted/10",
                    isDragging ? "border-primary bg-primary/5" : "border-muted-foreground/25",
                    value ? "border-green-500/50 bg-green-50/50 dark:bg-green-900/10" : ""
                )}
            >
                <input
                    ref={inputRef}
                    type="file"
                    className="hidden"
                    accept={accept}
                    onChange={handleChange}
                />

                {value ? (
                    <div className="flex flex-col items-center gap-2 p-4 text-center animate-in fade-in zoom-in duration-300">
                        <div className="h-10 w-10 rounded-full bg-green-100 dark:bg-green-900/30 flex items-center justify-center text-green-600 dark:text-green-400">
                            <CheckCircle2 className="h-6 w-6" />
                        </div>
                        <div className="space-y-1">
                            <p className="text-sm font-medium text-foreground max-w-[200px] truncate">
                                {value.name}
                            </p>
                            <p className="text-xs text-muted-foreground">
                                {(value.size / 1024 / 1024).toFixed(2)} MB
                            </p>
                        </div>
                        <button
                            onClick={handleRemove}
                            className="absolute top-2 right-2 p-1 rounded-full hover:bg-destructive/10 text-muted-foreground hover:text-destructive transition-colors"
                        >
                            <X className="h-4 w-4" />
                        </button>
                    </div>
                ) : (
                    <div className="flex flex-col items-center gap-2 p-4 text-center text-muted-foreground">
                        <div className="h-10 w-10 rounded-full bg-muted flex items-center justify-center">
                            <UploadCloud className="h-6 w-6" />
                        </div>
                        <div className="space-y-1">
                            <p className="text-sm font-medium text-foreground">
                                {label || "Click to upload or drag and drop"}
                            </p>
                            <p className="text-xs">
                                PDF, DOC up to 10MB
                            </p>
                        </div>
                    </div>
                )}
            </div>
        </div>
    )
}
