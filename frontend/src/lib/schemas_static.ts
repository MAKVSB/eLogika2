import z from 'zod/v4';
import { en, cs } from 'zod/v4/locales';
import { getLocale } from '$lib/paraglide/runtime';
const locale = getLocale();
if (locale === 'cs') {
	z.config(cs());
} else {
	z.config(en());
}

export const UserChangePassRequestSchemaStatic = z
	.object({
		oldPassword: z.string(),
		newPassword: z.string(),
		newPasswordRep: z.string(),
	})
	.refine(({ newPassword, newPasswordRep }) => {
		if (newPassword !== newPasswordRep) {
			return [
				{
					code: 'custom',
					message: 'Passwords must match',
					path: ['newPassword'],
				},
				{
					code: 'custom',
					message: 'Passwords must match',
					path: ['newPasswordRep'],
				},
			];
		}
		return true;
	});
export type UserChangePassRequest = z.infer<typeof UserChangePassRequestSchemaStatic>;

export const TermsInsertRequestSchema = z.object({
	name: z.string(),
	activeFrom: z.iso.datetime(),
	activeTo: z.iso.datetime(),
	requiresSign: z.boolean(),
	signInFrom: z.iso.datetime(),
	signInTo: z.iso.datetime(),
	signOutFrom: z.iso.datetime(),
	signOutTo: z.iso.datetime(),
	classroom: z.string(),
	studentsMax: z.number(),
	tries: z.number(),
});
export type TermsInsertRequest = z.infer<typeof TermsInsertRequestSchema>;

export const TermGradeExportRequestSchema = z.object({
	courseItems: z.string().array(),
	sumUp: z.boolean(),
	roundMode: z.string(),
	termId: z.number(),
});
export type TermGradeExportRequest = z.infer<typeof TermGradeExportRequestSchema>;

export const AutoBonusSetCourseItemsRequestSchema = z.object({
	courseItemIds: z.string().array().nullable(),
});
export type AutoBonusSetCourseItemsRequest = z.infer<typeof AutoBonusSetCourseItemsRequestSchema>;
