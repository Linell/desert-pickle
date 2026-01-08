import { useState, useCallback } from "react";

export function useEntityDrawer() {
  const [selectedEntityId, setSelectedEntityId] = useState<string | null>(null);
  const [isOpen, setIsOpen] = useState(false);

  const open = useCallback((entityId: string) => {
    setSelectedEntityId(entityId);
    setIsOpen(true);
  }, []);

  const close = useCallback(() => {
    setIsOpen(false);
  }, []);

  const navigateTo = useCallback((entityId: string) => {
    setSelectedEntityId(entityId);
  }, []);

  return { selectedEntityId, isOpen, open, close, navigateTo };
}
