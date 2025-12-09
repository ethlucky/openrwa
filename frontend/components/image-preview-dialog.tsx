import * as React from "react"
import { X } from "lucide-react"
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Button } from "@/components/ui/button"

interface ImagePreviewDialogProps {
    open: boolean
    onOpenChange: (open: boolean) => void
    imageUrl: string
    imageName?: string
}

export function ImagePreviewDialog({
    open,
    onOpenChange,
    imageUrl,
    imageName = "Image"
}: ImagePreviewDialogProps) {
    return (
        <Dialog open={open} onOpenChange={onOpenChange}>
            <DialogContent className="max-w-4xl max-h-[90vh] overflow-auto">
                <DialogHeader>
                    <DialogTitle>{imageName}</DialogTitle>
                </DialogHeader>
                <div className="relative w-full">
                    <img
                        src={imageUrl}
                        alt={imageName}
                        className="w-full h-auto rounded-lg"
                    />
                </div>
            </DialogContent>
        </Dialog>
    )
}
