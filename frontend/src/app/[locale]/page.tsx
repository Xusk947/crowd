import CreateApiForm from "./_components/create-api-form";
import { getTranslations } from 'next-intl/server';

export default async function Home() {
    const t = await getTranslations('HomePage');

    return (
        <div className="container mx-auto py-10">
            <div className="text-center mb-8">
                <h1 className="text-4xl font-bold mb-3">{t('createApiTitle')}</h1>
                <p className="text-muted-foreground text-lg">
                    {t('createApiDescription')}
                </p>
            </div>
            <CreateApiForm />
        </div>
    );
}
