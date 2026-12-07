import EditEventPage from "../../../../components/EditEventPage";
export default function Page({ params }: { params: { id: string } }) {
return <EditEventPage id={params.id} />;
}