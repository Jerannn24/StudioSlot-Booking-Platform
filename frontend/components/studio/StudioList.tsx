import { Studio } from "@/types/studio";
import StudioCard from "./StudioCard";

async function getStudios(): Promise<Studio[]> {
  const response = await fetch("http://backend:8080/api/studio", {
    cache: "no-store",
  });

  if (!response.ok) {
    throw new Error("Failed to fetch studios");
  }

  const data = await response.json();

  return data.map((studio: any) => ({
    id: studio.studio_id,
    name: studio.name,
    description: studio.description,
    location: studio.location,
    imageUrl: studio.image_url,
    isOpen: studio.is_open,
  }));
}

async function StudioList() {
  const studios = await getStudios();

  if (studios.length === 0) {
    return (
      <div className="flex min-h-40 items-center justify-center">
        <p className="text-muted-foreground">
          No studios available.
        </p>
      </div>
    );
  }

  return (
    <div className="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3">
      {studios.map((studio, index) => (
        <StudioCard key={`studio-${index}`} studio={studio} />
      ))}
    </div>
  );
}

export default StudioList;