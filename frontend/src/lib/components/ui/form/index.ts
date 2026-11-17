import TextInput from './form-input-text.svelte';
import ValueUnit from './form-input-value-unit.svelte';
import YearInput from './form-input-year.svelte';
import MultiSelect from './form-input-select-multi.svelte';
import MultiSelectSearch from './form-input-select-multi-search.svelte';
import SingleSelect from './form-input-select-single.svelte';
import SingleSelectSearch from './form-input-select-single-search.svelte';
import Checkbox from './form-input-checkbox.svelte';
import Tiptap from './form-tiptap.svelte';
import Form from './form.svelte';
import Button from './form-button.svelte';
import Wrapper from './form-input-wrapper.svelte';
import TextArea from './form-input-textarea.svelte';
import type z from 'zod/v4';
import type { ErrorObject, SelectOption, SelectOptions } from './types';

export {
	Form as Root,
	TextInput,
	ValueUnit,
	YearInput,
	TextArea,
	SingleSelect,
	SingleSelectSearch,
	MultiSelect,
	MultiSelectSearch,
	Checkbox,
	Button,
	Tiptap,
	Wrapper,
	type SelectOptions,
	type SelectOption,
	type ErrorObject,
};

export type FormData<T extends z.ZodType<any, any, any>> = {
	schema: T;
	fields: z.infer<T>;
	errors: ErrorObject;
	isSubmitting: boolean;
};

export function createForm<T extends z.ZodType<any, any, any>>(
	schema: T,
	defaultFormData: z.infer<T>,
): FormData<T> {
	return {
		schema: schema,
		fields: defaultFormData,
		errors: {} as ErrorObject,
		isSubmitting: false,
	};
}
