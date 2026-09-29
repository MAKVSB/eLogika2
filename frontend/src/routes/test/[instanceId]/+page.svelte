<script lang="ts">
	import * as Sidebar from '$lib/components/ui/sidebar/index.js';
	import AppHeader from '$lib/components/app-header.svelte';
	import { onDestroy, onMount, tick } from 'svelte';
	import {
		QuestionFormatEnum,
		TestInstanceEventTypeEnum,
		TestInstanceStateEnum,
		type TestInstanceDTO,
		type TestInstanceFinishRequest,
		type TestInstanceFinishResponse,
		type TestInstanceGetResponse,
		type TestInstanceQuestionAnswerDTO,
		type TestInstanceQuestionDTO,
		type TestInstanceSaveRequest,
		type TestInstanceSaveResponse,
		type TestInstanceStartResponse,
	} from '$lib/api_types';
	import { API } from '$lib/services/api.svelte';
	import ExamLogger from './ExamLogger';
	import Loader from '$lib/components/ui/loader/loader.svelte';
	import { Button } from '$lib/components/ui/button';
	import { m } from '$lib/paraglide/messages';
	import TestSidebar from './test-sidebar.svelte';
	import TiptapRenderer from '$lib/components/tiptap-renderer/tiptap-renderer.svelte';
	import Tiptap from '$lib/components/tiptap/Tiptap.svelte';
	import * as Table from '$lib/components/ui/table/index.js';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import { record } from '@rrweb/record';
	import { isStorageAvailable } from '$lib/swdb';
	import { dev } from '$app/environment';
	import GlobalState from '$lib/shared.svelte';
	import { ParaglideMessage } from '@inlang/paraglide-js-svelte';

	let { params } = $props();

	let instanceData: TestInstanceDTO | undefined = $state();
	let instanceDataLoading: boolean = $state(true);

	let indexDBAvailable = $state(false);
	let isPersistentStorage = $state(false);
	let isSessionValid = $derived(instanceData?.sessionToken != '');

	let logger: ExamLogger = new ExamLogger({
		instanceId: params.instanceId,
		includeDebugWidget: dev,
		endpoint: import.meta.env.VITE_API_URL + `/api/v2/tests/${params.instanceId}/telemetry`,
		testedUserId: GlobalState.loggedUser!.id,
	});

	async function LoadTestInstance() {
		instanceDataLoading = true;
		API.request<null, TestInstanceGetResponse>(`/api/v2/tests/${params.instanceId}`)
			.then(async (res) => {
				if (
					res.instanceData.state == TestInstanceStateEnum.ACTIVE ||
					res.instanceData.state == TestInstanceStateEnum.READY
				) {
					logger.assignToken(res.instanceData.sessionToken);
					logger.event_start();
					if (res.instanceData.recordSession) {
						logger.rrweb_start();
					}
				}

				if (res.instanceData.state == TestInstanceStateEnum.FINISHED) {
					syncData();
				}

				instanceData = res.instanceData;

				endTime = Math.floor(new Date(res.instanceData.endsAt as string).getTime() / 1000);
				instanceDataLoading = false;
			})
			.catch(() => {
				instanceDataLoading = false;
			});
	}

	async function requestPersistentStorage() {
		if (navigator.storage && navigator.storage.persist) {
			return await navigator.storage.persist();
		}
		return false;
	}

	let timeUpdateInterval = $state<NodeJS.Timeout>();
	onMount(() => {
		timeUpdateInterval = setInterval(() => {
			currentTime = Math.floor(Date.now() / 1000);
		}, 1000);
		isStorageAvailable()
			.then((res) => {
				if (res.available) {
					indexDBAvailable = true;
					LoadTestInstance();
				} else {
					indexDBAvailable = false;
					instanceDataLoading = false;
				}
			})
			.catch(() => {
				indexDBAvailable = false;
			});
		requestPersistentStorage()
			.then((res) => {
				if (res) {
					isPersistentStorage = true;
				} else {
					isPersistentStorage = false;
				}
			})
			.catch(() => {
				console.error('aa', false);
			});
		return () => {
			logger.destroy();
			if (timeUpdateInterval) clearInterval(timeUpdateInterval);
		};
	});

	onDestroy(() => {});

	const startTest = async () => {
		logger.record(TestInstanceEventTypeEnum.TESTSTART);
		await API.request<null, TestInstanceStartResponse>(`/api/v2/tests/${params.instanceId}/start`, {
			method: 'PUT',
		})
			.then(() => LoadTestInstance())
			.catch(() => {});
	};

	let endTime: number = $state(new Date().getTime() / 1000);

	function formatTime(seconds: number): string {
		const h = Math.floor(seconds / 3600);
		const m = Math.floor((seconds % 3600) / 60);
		const s = seconds % 60;
		return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
	}

	let currentTime = $state(Math.floor(Date.now() / 1000));
	let timeLeft = $derived.by(() => {
		const timeDiff = endTime - currentTime;
		if (timeDiff < 0) {
			if (instanceData?.state == TestInstanceStateEnum.ACTIVE) {
				finishTest();
			}
		}
		return formatTime(endTime - currentTime);
	});

	const saveAnswers = async (instanceQuestionData: TestInstanceQuestionDTO) => {
		const res = await API.request<TestInstanceSaveRequest, TestInstanceSaveResponse>(
			`/api/v2/tests/${params.instanceId}/save`,
			{
				method: 'PUT',
				body: {
					id: instanceQuestionData.id,
					answers: instanceQuestionData.answers.map((a: TestInstanceQuestionAnswerDTO) => {
						return {
							id: a.id,
							selected: a.selected,
						};
					}),
					textAnswer: instanceQuestionData.textAnswer,
					sessionToken: instanceData?.sessionToken ?? '',
				},
			},
		);
		if (res.invalidSession) {
			if (instanceData) {
				instanceData.sessionToken = '';
			}
		}
	};

	async function finishTest() {
		if (instanceData && instanceData.questions) {
			await API.request<TestInstanceFinishRequest, TestInstanceFinishResponse>(
				`/api/v2/tests/${params.instanceId}/finish`,
				{
					method: 'PUT',
					body: {
						questions: instanceData?.questions.map((q) => {
							return {
								id: q.id,
								textAnswer: q.textAnswer,
								answers: q.answers.map((a) => {
									return {
										id: a.id,
										selected: a.selected,
									};
								}),
							};
						}),
					},
				},
			)
				.then(() => {
					logger.event_stop();
					logger.rrweb_stop();
					syncData();
					if (instanceData) {
						instanceData.state = TestInstanceStateEnum.FINISHED;
					}
				})
				.catch(() => {});
		}
	}

	let questionIndex = $state(0);
	let selectedQuestion = $derived.by(() => {
		if (instanceData) {
			if (instanceData.questions) {
				if (questionIndex <= instanceData.questions.length) {
					return instanceData?.questions[questionIndex];
				}
			}
		}
		return undefined;
	});

	let canSwitchQuestion = (direction: 'next' | 'prev', currentIndex: number): boolean => {
		if (instanceData?.questions) {
			if (direction == 'prev') {
				return currentIndex != 0;
			} else {
				return currentIndex != instanceData.questions.length - 1;
			}
		}
		return false;
	};

	function switchQuestion(newQuestionIndex: number) {
		if (instanceData && instanceData.questions) {
			if (selectedQuestion) {
				saveAnswers(selectedQuestion);
			}
			questionIndex = newQuestionIndex % instanceData.questions.length;
			logger.record(TestInstanceEventTypeEnum.QUESTIONSWITCHED, {
				questionId: instanceData.questions[questionIndex].id,
				questionOrder: questionIndex,
			});
		}

		setTimeout(async () => {
			record.freezePage();
			await tick();
			record.takeFullSnapshot();
		}, 0);
	}

	let syncFinished = $state(false);
	async function syncData() {
		console.log('im trying');
		if (!syncFinished) {
			const result = await Promise.all([logger.rrweb_syncAllLogs(), logger.eventlog_syncAllLogs()]);
			console.log(result);
			if (result[0] == 0 && result[1] == 0) {
				syncFinished = true;
			}
			setTimeout(() => {
				syncData();
			}, 1000);
		}
	}
</script>

<div class="[--header-height:calc(--spacing(14))]">
	<Sidebar.Provider class="flex flex-col">
		<AppHeader />
		{#if instanceDataLoading}
			<Loader></Loader>
		{:else if !indexDBAvailable}
			<Sidebar.Inset>
				<div class="flex h-full flex-col items-center gap-4 pt-40">
					<h1 class="text-2xl">Testing Environment Not Ready</h1>
					<p class="max-w-180">
						To ensure your progress is saved securely and protected against internet interruptions,
						this test requires access to local browser storage and at least 5 GB of available disk
						space.
					</p>
					<p class="max-w-180">
						Index DB available: {indexDBAvailable}<br />
						Persistent storage: {isPersistentStorage}<br />
					</p>
				</div>
			</Sidebar.Inset>
		{:else if instanceData?.state == TestInstanceStateEnum.ACTIVE && !isSessionValid}
			<Sidebar.Inset>
				<div class="flex h-full flex-col items-center gap-4 pt-40 text-center">
					<h1 class="text-2xl">Multiple sessions detected</h1>
					<p class="max-w-180">
						To keep your progress safe, we only allow one active session at a time. You might have
						opened this test in another tab or on a different device.
					</p>
					<p>Refresh the page to continue on this device.</p>
				</div>
			</Sidebar.Inset>
		{:else if instanceData}
			{#if instanceData.state == TestInstanceStateEnum.READY}
				<Sidebar.Inset>
					<div class="flex h-full flex-col items-center gap-4 pt-40">
						<h1 class="text-2xl">
							{m.testwriter_test_ready()}
						</h1>
						<div class="flex max-w-250 flex-col gap-8 px-10 text-center">
							<p>
								{m.testwriter_test_ready_timelimit({ x: instanceData.timeLimit })}
							</p>
							<p>
								{m.testwriter_test_ready_warning()}
							</p>
							<p>
								<b>{m.testwriter_test_ready_consent()}</b>
							</p>
						</div>

						{#if !isPersistentStorage}
							<p class="max-w-180 text-sm">
								<ParaglideMessage message={m.testwriter_storagenotice}>
									{#snippet b({ children })}
										<strong>
											{@render children?.()}
										</strong>
									{/snippet}
								</ParaglideMessage>
							</p>
						{/if}

						<Button variant="default" onclick={startTest}
							>{m.testwriter_test_ready_startbtn()}</Button
						>
					</div>
				</Sidebar.Inset>
			{:else if instanceData.state == TestInstanceStateEnum.FINISHED}
				{#if syncFinished}
					<Sidebar.Inset>
						<div class="flex h-full flex-col items-center justify-center gap-4 pt-40 text-center">
							<h1 class="text-2xl">
								{m.testwriter_test_finished()}
							</h1>
							<p>
								{m.testwriter_test_finished_limit({ x: instanceData.timeLimit })} <br />
								{m.testwriter_test_finished_close()}
							</p>
						</div>
					</Sidebar.Inset>
				{:else}
					<Sidebar.Inset>
						<div class="flex h-full flex-col items-center justify-center gap-4 pt-40 text-center">
							<h1 class="text-2xl">{m.testwriter_telemetry_upload_wait()}</h1>
						</div>
					</Sidebar.Inset>
				{/if}
			{:else if instanceData.state == TestInstanceStateEnum.ACTIVE}
				<div class="flex flex-1">
					<TestSidebar {questionIndex} {instanceData} changeQuestionCallback={switchQuestion} />
					<Sidebar.Inset>
						<div class="mx-auto flex w-full flex-1 flex-col contain-inline-size">
							<div class="m-8 flex h-full flex-col gap-8">
								<div class="rr-ignore text-right">
									{m.testwriter_timeleft()}
									<span class="text-red-500">
										{timeLeft}
									</span>
								</div>
								{#if selectedQuestion}
									{#key selectedQuestion.id}
										<div>
											<h1 class="font-bold">{m.testwriter_question()}:</h1>
											<div class="border p-4">
												<TiptapRenderer
													jsonContent={selectedQuestion.content!}
													courseId={instanceData.courseId}
													filesToken={instanceData.filesToken}
												></TiptapRenderer>
											</div>
										</div>
										<div>
											<h1 class="font-bold">{m.testwriter_answer()}:</h1>
											{#if selectedQuestion.questionFormat == QuestionFormatEnum.ABCD}
												<Table.Root>
													<Table.Body>
														{#each selectedQuestion.answers as answer (answer.id)}
															<Table.Row>
																<Table.Cell class="p-4">
																	<Checkbox
																		bind:checked={answer.selected}
																		onclick={() => {
																			setTimeout(() => {
																				logger.record(TestInstanceEventTypeEnum.ANSWERCHANGED, {
																					type: selectedQuestion.questionFormat,
																					questionId: selectedQuestion.id,
																					questionOrder: selectedQuestion.order,
																					answerOrder: answer.order,
																					answerId: answer.id,
																					boolvalue: answer.selected,
																				});
																			}, 0);
																		}}
																	></Checkbox>
																</Table.Cell>
																<Table.Cell class="w-full">
																	{#if answer.content}
																		<TiptapRenderer
																			jsonContent={answer.content}
																			courseId={instanceData.courseId}
																			filesToken={instanceData.filesToken}
																		></TiptapRenderer>
																	{/if}
																</Table.Cell>
															</Table.Row>
														{/each}
													</Table.Body>
												</Table.Root>
											{:else if selectedQuestion.questionFormat == QuestionFormatEnum.OPEN}
												{#key selectedQuestion.id}
													<Tiptap
														bind:value={selectedQuestion.textAnswer}
														onblur={() => {
															logger.record(TestInstanceEventTypeEnum.ANSWERCHANGED, {
																type: selectedQuestion.questionFormat,
																textvalue: selectedQuestion.textAnswer,
															});
														}}
														courseId="0"
														filesToken=""
														enableFileUpload={false}
														enableFileLink={false}
													></Tiptap>
												{/key}
											{/if}
										</div>
									{/key}
								{:else}
									Failed to load instance data. Please refresh the page
								{/if}
								<div class="flex-grow"></div>
								<div class="flex justify-evenly">
									<Button
										disabled={!canSwitchQuestion('prev', questionIndex)}
										onclick={() => {
											switchQuestion(questionIndex - 1);
										}}
									>
										{m.testwriter_previous()}
									</Button>
									<Button
										disabled={!canSwitchQuestion('next', questionIndex)}
										onclick={() => {
											switchQuestion(questionIndex + 1);
										}}
									>
										{m.testwriter_next()}
									</Button>
									<Button
										variant="destructive"
										onclick={() => {
											finishTest();
										}}
									>
										{m.testwriter_saveandsend()}
									</Button>
								</div>
							</div>
						</div>
					</Sidebar.Inset>
				</div>
			{/if}
		{:else}
			Failed to load test data
		{/if}
	</Sidebar.Provider>
</div>
