"use client"

import { useState, useRef } from "react"
import { Upload, X, FileText, CheckCircle2, Loader2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import { toast } from "sonner"
import { uploadFile } from "@/lib/api"
import Image from "next/image"

interface FileUploadProps {
    category: "marketing" | "trust" | "sensitive"
    fileCategory?: string // e.g., 'audit_report', 'legal_contract'
    onUploadComplete: (url: string, filename: string, hash: string) => void
    accept?: string
    maxSizeMB?: number
    label?: string
    multiple?: boolean
}

export function FileUpload({
    category,
    fileCategory,
    onUploadComplete,
    accept = "*",
    maxSizeMB = 10,
    label = "Drag & drop file here or click to upload",
    multiple = false
}: FileUploadProps) {
    const [isDragging, setIsDragging] = useState(false)
    const [isUploading, setIsUploading] = useState(false)
    const [uploadedFile, setUploadedFile] = useState<{ url: string, filename: string } | null>(null)
    const fileInputRef = useRef<HTMLInputElement>(null)

    const handleDragOver = (e: React.DragEvent) => {
        e.preventDefault()
        setIsDragging(true)
    }

    const handleDragLeave = (e: React.DragEvent) => {
        e.preventDefault()
        setIsDragging(false)
    }

    const handleDrop = async (e: React.DragEvent) => {
        e.preventDefault()
        setIsDragging(false)

        if (e.dataTransfer.files && e.dataTransfer.files.length > 0) {
            await handleUpload(Array.from(e.dataTransfer.files))
        }
    }

    const handleFileSelect = async (e: React.ChangeEvent<HTMLInputElement>) => {
        if (e.target.files && e.target.files.length > 0) {
            await handleUpload(Array.from(e.target.files))
        }
    }

    const handleUpload = async (files: File[]) => {
        setIsUploading(true)
        try {
            for (const file of files) {
                // Validate size
                if (file.size > maxSizeMB * 1024 * 1024) {
                    toast.error(`File ${file.name} too large. Max size is ${maxSizeMB}MB`)
                    continue
                }

                try {
                    const result = await uploadFile(file, category, fileCategory)
                    if (!multiple) {
                        setUploadedFile({ url: result.url, filename: result.filename })
                    }
                    onUploadComplete(result.url, result.filename, result.sha256_hash)
                    toast.success(`${file.name} uploaded successfully`)
                } catch (error) {
                    console.error(`Upload failed for ${file.name}:`, error)
                    toast.error(`Failed to upload ${file.name}`)
                }
            }
        } finally {
            setIsUploading(false)
            // Reset input if multiple to allow selecting same files again if needed
            if (multiple && fileInputRef.current) {
                fileInputRef.current.value = ""
            }
        }
    }

    const handleRemove = (e: React.MouseEvent) => {
        e.stopPropagation()
        setUploadedFile(null)
        if (fileInputRef.current) {
            fileInputRef.current.value = ""
        }
    }

    return (
        <div className="w-full">
            <input
                type="file"
                ref={fileInputRef}
                className="hidden"
                accept={accept}
                onChange={handleFileSelect}
                multiple={multiple}
            />

            {!uploadedFile || multiple ? (
                <div
                    onClick={() => fileInputRef.current?.click()}
                    onDragOver={handleDragOver}
                    onDragLeave={handleDragLeave}
                    onDrop={handleDrop}
                    className={`
                        border-2 border-dashed rounded-lg p-8 
                        flex flex-col items-center justify-center 
                        cursor-pointer transition-colors
                        ${isDragging ? "border-primary bg-primary/5" : "border-muted-foreground/25 hover:bg-muted/50"}
                    `}
                >
                    {isUploading ? (
                        <div className="flex flex-col items-center text-muted-foreground">
                            <Loader2 className="h-8 w-8 mb-2 animate-spin" />
                            <p>Uploading...</p>
                        </div>
                    ) : (
                        <div className="flex flex-col items-center text-muted-foreground">
                            <Upload className="h-8 w-8 mb-2" />
                            <p className="text-center">{label}</p>
                            <p className="text-xs mt-1">Max size: {maxSizeMB}MB</p>
                        </div>
                    )}
                </div>
            ) : (
                <div className="border rounded-lg p-4 flex items-center justify-between bg-muted/30">
                    <div className="flex items-center space-x-3 overflow-hidden">
                        <div className="bg-primary/10 p-2 rounded-full">
                            {uploadedFile.filename.match(/\.(jpg|jpeg|png|gif|webp)$/i) ? (
                                <FileText className="h-5 w-5 text-primary" />
                            ) : (
                                <FileText className="h-5 w-5 text-primary" />
                            )}
                        </div>
                        <div className="truncate">
                            <p className="text-sm font-medium truncate">{uploadedFile.filename}</p>
                            <p className="text-xs text-green-600 flex items-center">
                                <CheckCircle2 className="h-3 w-3 mr-1" />
                                Uploaded
                            </p>
                        </div>
                    </div>
                    <Button
                        variant="ghost"
                        size="icon"
                        onClick={handleRemove}
                        className="text-muted-foreground hover:text-destructive"
                    >
                        <X className="h-4 w-4" />
                    </Button>
                </div>
            )}
        </div>
    )
}
