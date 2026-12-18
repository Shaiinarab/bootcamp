interface Bootcamp {
    id: string;
    name: string;
    theme: string;
    status: string;
    week: string;
}
interface BootcampList {
    bootcamps: Bootcamp[];
    lastUpdated: string;
    source: string;
}
declare class BootcampApp {
    private bootcamps;
    init(): Promise<void>;
    private loadBootcamps;
    private renderBootcamps;
    onHtmxBeforeRequest(event: any): void;
    onHtmxAfterSwap(event: any): void;
}
