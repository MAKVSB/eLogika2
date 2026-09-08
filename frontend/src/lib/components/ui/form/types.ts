export type ErrorObject = {
	[key: string]: string | ErrorObject;
};
export type ValidatedForm = {
	schema?: any;
	fields: any;
	errors: ErrorObject;
	isSubmitting: boolean;
};

export type SelectOption<T = any> = {
	value: T;
	display: string;
	enabled?: boolean;
	tooltip?: string;
	childs?: SelectOptions<T>;
};

export type SelectOptions<T = any> = SelectOption<T>[];
