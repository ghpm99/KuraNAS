import { appRoutes } from '@/app/routes';
import { navigationItems } from './navigationItems';

describe('navigationItems', () => {
    it('lists the robot vacuum right before the settings', () => {
        const itemRoutes = navigationItems.map((item) => item.href);
        const vacuumPosition = itemRoutes.indexOf(appRoutes.vacuum);

        expect(vacuumPosition).toBeGreaterThan(-1);
        expect(itemRoutes[vacuumPosition + 1]).toBe(appRoutes.settings);
    });

    it('labels the robot vacuum item with its own translation keys', () => {
        const vacuumItem = navigationItems.find((item) => item.href === appRoutes.vacuum);

        expect(vacuumItem?.labelKey).toBe('NAV_VACUUM');
        expect(vacuumItem?.descriptionKey).toBe('VACUUM_PAGE_DESCRIPTION');
    });

    it('lists documents right after videos with its own translation keys', () => {
        const itemRoutes = navigationItems.map((item) => item.href);
        const documentsPosition = itemRoutes.indexOf(appRoutes.documents);

        expect(itemRoutes[documentsPosition - 1]).toBe(appRoutes.videos);
        expect(navigationItems[documentsPosition]?.labelKey).toBe('NAV_DOCUMENTS');
        expect(navigationItems[documentsPosition]?.descriptionKey).toBe('DOCUMENTS_PAGE_DESCRIPTION');
    });

    it('lists the download from URL tool right before the captures with its own translation keys', () => {
        const itemRoutes = navigationItems.map((item) => item.href);
        const ingestPosition = itemRoutes.indexOf(appRoutes.ingest);

        expect(itemRoutes[ingestPosition + 1]).toBe(appRoutes.captures);
        expect(navigationItems[ingestPosition]?.labelKey).toBe('NAV_INGEST');
        expect(navigationItems[ingestPosition]?.descriptionKey).toBe('INGEST_PAGE_DESCRIPTION');
    });

    it('lists the jobs entry linking to /jobs with its own translation keys', () => {
        const jobsItem = navigationItems.find((item) => item.href === '/jobs');

        expect(jobsItem?.href).toBe(appRoutes.jobs);
        expect(jobsItem?.labelKey).toBe('NAV_JOBS');
        expect(jobsItem?.descriptionKey).toBe('JOBS_PAGE_DESCRIPTION');
    });

    it('lists the e-mail entry with its own translation keys', () => {
        const emailItem = navigationItems.find((item) => item.href === appRoutes.email);

        expect(emailItem?.labelKey).toBe('NAV_EMAIL');
        expect(emailItem?.descriptionKey).toBe('EMAIL_PAGE_DESCRIPTION');
    });

    it('has no repeated destination', () => {
        const itemRoutes = navigationItems.map((item) => item.href);

        expect(new Set(itemRoutes).size).toBe(itemRoutes.length);
    });

    it('lists the activity diary between analytics and the robot vacuum with its own translation keys', () => {
        const itemRoutes = navigationItems.map((item) => item.href);
        const diaryPosition = itemRoutes.indexOf(appRoutes.activityDiary);

        expect(diaryPosition).toBeGreaterThan(-1);
        expect(itemRoutes[diaryPosition - 1]).toBe(appRoutes.analytics);
        expect(itemRoutes[diaryPosition + 1]).toBe(appRoutes.vacuum);
        expect(navigationItems[diaryPosition]?.labelKey).toBe('NAV_ACTIVITY_DIARY');
        expect(navigationItems[diaryPosition]?.descriptionKey).toBe('ACTIVITY_DIARY_SUBTITLE');
    });

    it('lists the vault with its own translation keys', () => {
        const vaultItem = navigationItems.find((item) => item.href === appRoutes.vault);

        expect(vaultItem?.labelKey).toBe('NAV_VAULT');
        expect(vaultItem?.descriptionKey).toBe('VAULT_PAGE_DESCRIPTION');
    });
});
