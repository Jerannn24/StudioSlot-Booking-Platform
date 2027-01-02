
import { Studio } from "@/types/studio";
import Image from "next/image";
import Link from "next/link";

import {
  Card,
  CardContent,
  CardFooter,
  CardHeader,
  CardTitle,
  CardDescription,
} from "@/components/ui/card";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

function StudioCard({ studio }: { studio: Studio }) {
  if (!studio) {
    return <div>No studio data available.</div>;
  }

  return (
    <Card className="overflow-hidden shadow-lg transition-all hover:-translate-y-1">
      <Link href={`/studio/${studio.id}`}>
        <div className="relative h-48 w-full">
          <Image
            src={studio.imageUrl || "/images/studio-default.jpg"}
            alt={studio.name}
            fill
            className="object-cover"
          />
        </div>
      </Link>

      <CardHeader>
        <div className="flex items-center justify-between gap-2">
          <CardTitle>{studio.name}</CardTitle>

          <Badge variant={studio.isOpen ? "default" : "destructive"}>
            {studio.isOpen ? "Open" : "Closed"}
          </Badge>
        </div>

        <CardDescription>
          {studio.location}
        </CardDescription>
      </CardHeader>

      <CardContent>
        <p className="line-clamp-2 text-sm text-muted-foreground">
          {studio.description}
        </p>
      </CardContent>

      <CardFooter>
        <Link href={`/studio/${studio.id}`}>
          <Button className="w-full hover:cursor-pointer">
            View Studio
          </Button>
        </Link>
      </CardFooter>
    </Card>
  );
}

export default StudioCard;
