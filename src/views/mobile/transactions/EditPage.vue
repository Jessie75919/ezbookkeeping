<template>
    <f7-page :class="{ 'quick-entry-page': isQuickEntryMode }" @page:afterin="onPageAfterIn" @page:beforeout="onPageBeforeOut">
        <f7-navbar :class="{ 'moze-navbar': isQuickEntryMode }">
            <f7-nav-left :class="{ 'disabled': loading }" v-if="isQuickEntryMode">
                <button type="button" class="moze-nav-circle-btn" :aria-label="tt('Back')" @click="onCloseQuickEntry">
                    <f7-icon f7="xmark"></f7-icon>
                </button>
            </f7-nav-left>
            <f7-nav-left :class="{ 'disabled': loading }" :back-link="tt('Back')" v-else></f7-nav-left>
            <f7-nav-title :title="tt(title)"></f7-nav-title>
            <f7-nav-right :class="{ 'navbar-compact-icons': true, 'disabled': loading }" v-if="mode !== TransactionEditPageMode.View || transaction.type !== TransactionType.ModifyBalance">
                <f7-link :class="{ 'moze-nav-circle-btn': isQuickEntryMode }" icon-f7="ellipsis" :aria-label="tt('More')" @click="showMoreActionSheet = true"></f7-link>
                <f7-link :class="{ 'moze-nav-circle-btn moze-nav-confirm-btn': isQuickEntryMode, 'disabled': inputIsEmpty || submitting || recognizing }" icon-f7="checkmark" :aria-label="tt('Save')" @click="saveFromNumpad(AfterSaveAction.GoBack)" v-if="mode !== TransactionEditPageMode.View"></f7-link>
            </f7-nav-right>
        </f7-navbar>

        <div class="moze-type-tabs" :class="{ 'disabled': loading }" v-if="isQuickEntryMode">
            <button type="button"
                    class="moze-type-tab"
                    :class="{ 'active': mozeCategoryTab === 'suggested' }"
                    @click="mozeCategoryTab = 'suggested'">
                <span>建議</span>
            </button>
            <button type="button"
                    class="moze-type-tab"
                    :class="{ 'active': mozeCategoryTab === 'type' && transaction.type === TransactionType.Expense }"
                    @click="onMozeTypeTabClick(TransactionType.Expense)">
                <span>{{ tt('Expense') }}</span>
            </button>
            <button type="button"
                    class="moze-type-tab"
                    :class="{ 'active': mozeCategoryTab === 'type' && transaction.type === TransactionType.Income }"
                    @click="onMozeTypeTabClick(TransactionType.Income)">
                <span>{{ tt('Income') }}</span>
            </button>
            <button type="button"
                    class="moze-type-tab"
                    :class="{ 'active': mozeCategoryTab === 'type' && transaction.type === TransactionType.Transfer }"
                    @click="onMozeTypeTabClick(TransactionType.Transfer)">
                <span>{{ tt('Transfer') }}</span>
            </button>
        </div>

        <f7-block :class="{ 'subnav-segmented-bar': true, 'disabled': loading }" v-else>
            <f7-segmented strong round :class="{ 'readonly': pageTypeAndMode?.type === TransactionEditPageType.Transaction && mode !== TransactionEditPageMode.Add && mode !== TransactionEditPageMode.Edit }">
                <f7-button round :text="tt('Expense')" :active="transaction.type === TransactionType.Expense"
                           :disabled="pageTypeAndMode?.type === TransactionEditPageType.Transaction && mode !== TransactionEditPageMode.Add && mode !== TransactionEditPageMode.Edit && transaction.type !== TransactionType.Expense"
                           v-if="transaction.type !== TransactionType.ModifyBalance"
                           @click="onTransactionTypeChange(TransactionType.Expense)"></f7-button>
                <f7-button round :text="tt('Income')" :active="transaction.type === TransactionType.Income"
                           :disabled="pageTypeAndMode?.type === TransactionEditPageType.Transaction && mode !== TransactionEditPageMode.Add && mode !== TransactionEditPageMode.Edit && transaction.type !== TransactionType.Income"
                           v-if="transaction.type !== TransactionType.ModifyBalance"
                           @click="onTransactionTypeChange(TransactionType.Income)"></f7-button>
                <f7-button round :text="tt('Transfer')" :active="transaction.type === TransactionType.Transfer"
                           :disabled="pageTypeAndMode?.type === TransactionEditPageType.Transaction && mode !== TransactionEditPageMode.Add && mode !== TransactionEditPageMode.Edit && transaction.type !== TransactionType.Transfer"
                           v-if="transaction.type !== TransactionType.ModifyBalance"
                           @click="onTransactionTypeChange(TransactionType.Transfer)"></f7-button>
                <f7-button round :text="tt('Modify Balance')" :active="transaction.type === TransactionType.ModifyBalance"
                           v-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction && transaction.type === TransactionType.ModifyBalance"></f7-button>
            </f7-segmented>
        </f7-block>

        <f7-list strong inset dividers class="margin-vertical-half skeleton-text" v-if="loading">
            <f7-list-input label="Template Name" placeholder="Template Name" v-if="pageTypeAndMode?.type === TransactionEditPageType.Template"></f7-list-input>
            <f7-list-item
                class="transaction-edit-amount ebk-large-amount"
                header="Expense Amount" title="0.00">
            </f7-list-item>
            <f7-list-item
                class="transaction-edit-amount ebk-large-amount"
                header="Transfer In Amount" title="0.00" v-if="transaction.type === TransactionType.Transfer">
            </f7-list-item>
            <f7-list-item class="list-item-with-header-and-title list-item-title-hide-overflow" header="Category" title="Category Names" v-if="transaction.type !== TransactionType.ModifyBalance"></f7-list-item>
            <f7-list-item class="list-item-with-header-and-title" header="Account" title="Account Name"></f7-list-item>
            <f7-list-item class="list-item-with-header-and-title" header="Destination Account" title="Account Name" v-if="transaction.type === TransactionType.Transfer"></f7-list-item>
            <f7-list-item class="list-item-with-header-and-title" header="Transaction Time" title="YYYY/MM/DD HH:mm:ss" v-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction"></f7-list-item>
            <f7-list-item class="list-item-with-header-and-title" header="Scheduled Transaction Frequency" title="Every XXXXX" v-if="pageTypeAndMode?.type === TransactionEditPageType.Template && transaction instanceof TransactionTemplate && transaction.templateType === TemplateType.Schedule.type"></f7-list-item>
            <f7-list-item class="list-item-with-header-and-title list-item-title-hide-overflow list-item-no-item-after" header="Transaction Timezone" title="(UTC XX:XX) System Default" link="#" :no-chevron="mode === TransactionEditPageMode.View" v-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction || (pageTypeAndMode?.type === TransactionEditPageType.Template && transaction instanceof TransactionTemplate && transaction.templateType === TemplateType.Schedule.type)"></f7-list-item>
            <f7-list-item class="list-item-with-header-and-title list-item-title-hide-overflow" header="Geographic Location" title="No Location" v-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction"></f7-list-item>
            <f7-list-item header="Tags">
                <template #footer>
                    <f7-block class="margin-top-half no-padding no-margin">
                        <f7-chip class="transaction-edit-tag" text="None"></f7-chip>
                    </f7-block>
                </template>
            </f7-list-item>
            <f7-list-input type="textarea" label="Description" placeholder="Your transaction description (optional)"></f7-list-input>
        </f7-list>

        <div class="quick-entry-container" v-else-if="!loading && isQuickEntryMode">
            <div class="quick-entry-body">
                <category-icon-grid
                    v-if="hasVisibleCurrentCategories || mozeCategoryTab === 'suggested'"
                    :mode="mozeCategoryTab === 'suggested' ? 'suggested' : 'hierarchy'"
                    :categories="currentTypeCategories"
                    :suggested-items="suggestedCategoryItems"
                    :model-value="currentCategoryId"
                    :back-label="tt('Back')"
                    :add-label="tt('Add')"
                    :search-label="tt('Search')"
                    :search-placeholder="tt('Find category')"
                    :cancel-label="tt('Cancel')"
                    :no-result-label="tt('No available category')"
                    @update:model-value="onQuickCategorySelect"
                    @select-suggested="onSuggestedCategorySelect"
                    @add-subcategory="onAddSubCategory"
                    @add-primary-category="onAddPrimaryCategory"
                    @search-focus="showInlineNumpad = false"
                />

                <button type="button"
                        class="button quick-entry-template-button"
                        v-if="isAddingCategorizedTransaction"
                        aria-haspopup="dialog"
                        @mousedown.prevent
                        @click="openTransactionTemplatePicker">
                    <f7-icon f7="doc_plaintext" aria-hidden="true"></f7-icon>
                    {{ tt('Transaction Templates') }}
                </button>

                <div class="moze-form-sections">
                    <!-- Amount & Quick Category/Template Row -->
                    <div class="moze-media-amount-row">
                        <div class="moze-amount-stack">
                            <!-- Non-transfer Amount Pill -->
                            <div class="moze-pill-box moze-amount-pill"
                                 :class="{ 'active': showInlineNumpad && !isCommentFocused }"
                                 @click="openInlineNumpad('source')"
                                 v-if="transaction.type !== TransactionType.Transfer">
                                <span class="moze-currency-badge">{{ sourceAccountCurrency }}</span>
                                <div class="moze-amount-right">
                                    <div class="moze-amount-formula" v-if="numpadExpression">{{ numpadExpression }}</div>
                                    <div class="moze-amount-display" :class="sourceAmountClass">
                                        {{ getDisplayAmount(parseBigDecimal(transaction.sourceAmount), transaction.hideAmount, sourceAccountCurrency) }}
                                    </div>
                                </div>
                                <button type="button"
                                        class="moze-circle-action-btn"
                                        :aria-label="tt('Amount')"
                                        @click.stop="toggleInlineNumpad('source')">
                                    <f7-icon :f7="showInlineNumpad && !isCommentFocused ? 'chevron_down' : 'plus'"></f7-icon>
                                </button>
                            </div>

                            <!-- Transfer Dual Amount Pill -->
                            <div class="moze-transfer-amount-row" v-else>
                                <div class="moze-pill-box moze-transfer-amount-pill"
                                     :class="{ 'active': showInlineNumpad && !isCommentFocused && activeAmountField === 'source' }"
                                     @click="openInlineNumpad('source')">
                                    <span class="moze-currency-badge moze-currency-badge-sm">{{ sourceAccountCurrency }}</span>
                                    <div class="moze-transfer-amount-val">
                                        <div class="moze-amount-formula" v-if="activeAmountField === 'source' && numpadExpression">{{ numpadExpression }}</div>
                                        <span>{{ getDisplayAmount(parseBigDecimal(transaction.sourceAmount), transaction.hideAmount, sourceAccountCurrency) }}</span>
                                    </div>
                                </div>
                                <f7-icon f7="arrow_right" class="moze-transfer-arrow"></f7-icon>
                                <div class="moze-pill-box moze-transfer-amount-pill"
                                     :class="{ 'active': showInlineNumpad && !isCommentFocused && activeAmountField === 'destination' }"
                                     @click="openInlineNumpad('destination')">
                                    <span class="moze-currency-badge moze-currency-badge-sm">{{ destinationAccountCurrency }}</span>
                                    <div class="moze-transfer-amount-val">
                                        <div class="moze-amount-formula" v-if="activeAmountField === 'destination' && numpadExpression">{{ numpadExpression }}</div>
                                        <span>{{ getDisplayAmount(parseBigDecimal(transaction.destinationAmount), transaction.hideAmount, destinationAccountCurrency) }}</span>
                                    </div>
                                </div>
                            </div>

                            <!-- Category Breadcrumb & Quick Actions Pill -->
                            <div class="moze-pill-box moze-subinfo-pill" @click="showCategorySheet = true">
                                <f7-icon f7="doc_text" class="moze-subinfo-icon"></f7-icon>
                                <span class="moze-subinfo-text">
                                    <template v-if="currentPrimaryCategoryName || currentSecondaryCategoryName">
                                        {{ currentPrimaryCategoryName }}<template v-if="currentPrimaryCategoryName && currentSecondaryCategoryName"> · </template>{{ currentSecondaryCategoryName }}
                                    </template>
                                    <template v-else>{{ tt('Category') }}</template>
                                </span>
                                <button type="button"
                                        class="moze-circle-action-btn moze-star-btn"
                                        :aria-label="tt('More')"
                                        @click.stop="showMoreActionSheet = true">
                                    <f7-icon f7="star"></f7-icon>
                                </button>
                            </div>
                        </div>
                    </div>

                    <!-- Two-Column Pill Grid (Approach A: native ezBookkeeping fields) -->
                    <div class="moze-two-col-grid">
                        <!-- Row 1: Account + Primary Tag (or Destination Account for Transfer) -->
                        <button type="button"
                                class="moze-grid-pill"
                                :class="{ 'disabled': !allVisibleAccounts.length }"
                                @click="showSourceAccountSheet = true">
                            <span class="moze-grid-pill-text">{{ sourceAccountName || tt(sourceAccountTitle) }}</span>
                        </button>

                        <button type="button"
                                class="moze-grid-pill"
                                :class="{ 'disabled': !allVisibleAccounts.length }"
                                @click="showDestinationAccountSheet = true"
                                v-if="transaction.type === TransactionType.Transfer">
                            <span class="moze-grid-pill-text">{{ destinationAccountName || tt('Destination Account') }}</span>
                        </button>

                        <button type="button"
                                class="moze-grid-pill"
                                :class="{ 'is-placeholder': !primaryTagSummary }"
                                @click="showTransactionTagSheet = true"
                                v-else>
                            <span class="moze-grid-pill-text">{{ primaryTagSummary || tt('Tags') }}</span>
                        </button>

                        <!-- Row 2: Merchant (full-width pill, backed by "商家" TagGroup) -->
                        <button type="button"
                                class="moze-grid-pill moze-grid-pill-full"
                                :class="{ 'is-placeholder': !selectedMerchantName }"
                                @click="showMerchantPopup = true">
                            <span class="moze-grid-pill-text">{{ selectedMerchantName || '商家' }}</span>
                        </button>

                        <!-- Row 3: Date + Time -->
                        <button type="button"
                                class="moze-grid-pill"
                                @click="showDateTimeDialog('date')">
                            <span class="moze-grid-pill-text">{{ mozeDisplayDate }}</span>
                        </button>

                        <button type="button"
                                class="moze-grid-pill"
                                @click="showDateTimeDialog('time')">
                            <span class="moze-grid-pill-text">{{ mozeDisplayTime }}</span>
                        </button>
                    </div>

                    <!-- Optional Extra Pictures Strip (when >1 picture or pictures visible) -->
                    <div class="moze-pictures-strip"
                         v-if="transaction.pictures && transaction.pictures.length > 0">
                        <div class="moze-picture-chip"
                             :key="picIdx"
                             v-for="(pictureInfo, picIdx) in transaction.pictures"
                             @click="viewOrRemovePicture(pictureInfo)">
                            <image-box class="moze-picture-chip-img" alt="picture" :src="getTransactionPictureUrl(pictureInfo)" />
                        </div>
                        <button type="button"
                                class="moze-picture-add-chip"
                                v-if="canAddTransactionPicture"
                                @click="showOpenPictureDialog">
                            <f7-icon f7="plus"></f7-icon>
                        </button>
                    </div>

                    <!-- #Tags Strip -->
                    <div class="moze-tags-row" @click="showTransactionTagSheet = true">
                        <template v-if="normalTagIds.length">
                            <span class="moze-tag-chip" :key="tagId" v-for="tagId in normalTagIds">
                                #{{ allTagsMap[tagId]?.name ?? '' }}
                            </span>
                        </template>
                        <span class="moze-tags-placeholder" v-else>#{{ tt('Tags') }}</span>

                        <button type="button"
                                class="moze-extra-toggle-btn"
                                @click.stop="showQuickEntryAdvanced = !showQuickEntryAdvanced">
                            <f7-icon :f7="showQuickEntryAdvanced ? 'chevron_up' : 'slider_horizontal_3'"></f7-icon>
                        </button>
                    </div>

                    <!-- Collapsible Timezone & GeoLocation -->
                    <div class="moze-two-col-grid moze-advanced-grid" v-if="showQuickEntryAdvanced">
                        <button type="button"
                                class="moze-grid-pill moze-grid-pill-sm"
                                @click="showTimezonePopup = true">
                            <span class="moze-grid-pill-text">{{ transactionDisplayTimezone }}</span>
                        </button>
                        <button type="button"
                                class="moze-grid-pill moze-grid-pill-sm"
                                :class="{ 'is-placeholder': !transaction.geoLocation }"
                                @click="showGeoLocationActionSheet = true">
                            <span class="moze-grid-pill-text">{{ transaction.geoLocation ? formatCoordinate(transaction.geoLocation) : geoLocationStatusInfo }}</span>
                        </button>
                    </div>

                    <!-- Large Rounded Comment Box -->
                    <div class="moze-comment-box" :class="{ 'focused': isCommentFocused }">
                        <textarea ref="quickCommentInput"
                                  class="moze-comment-textarea"
                                  rows="4"
                                  :placeholder="tt('Description')"
                                  v-model="transaction.comment"
                                  @focus="onQuickCommentFocus"
                                  @blur="onQuickCommentBlur"></textarea>
                        <button type="button"
                                class="moze-comment-done-btn"
                                v-if="isCommentFocused"
                                @mousedown.prevent
                                @click="blurQuickComment">
                            {{ tt('Done') }}
                        </button>
                    </div>
                </div>
            </div>

            <div class="moze-numpad-dock" v-show="showInlineNumpad && !isCommentFocused">
                <div class="moze-numpad-bar">
                    <div class="moze-numpad-quick-dates">
                        <button type="button" class="quick-entry-date-pill" :class="{ 'active': isTransactionDateToday }" @click="setQuickDate(0)">{{ tt('Today') }}</button>
                        <button type="button" class="quick-entry-date-pill" :class="{ 'active': isTransactionDateYesterday }" @click="setQuickDate(-1)">{{ tt('Yesterday') }}</button>
                    </div>
                    <button type="button" class="moze-numpad-hide-btn" @click="showInlineNumpad = false">
                        <f7-icon f7="keyboard_chevron_compact_down"></f7-icon>
                    </button>
                </div>
                <inline-number-pad ref="inlineNumberPad"
                                   :min-value="TRANSACTION_MIN_AMOUNT"
                                   :max-value="TRANSACTION_MAX_AMOUNT"
                                   :currency="activeAmountCurrency"
                                   :disabled="inputIsEmpty || submitting || recognizing"
                                   :show-save-and-continue="mode === TransactionEditPageMode.Add"
                                   v-model="activeAmountModel"
                                   @update:expression="numpadExpression = $event"
                                   @confirm="saveFromNumpad(AfterSaveAction.GoBack)"
                                   @confirm:continue="saveFromNumpad(AfterSaveAction.StayWithNewTransaction)" />
            </div>
        </div>

        <f7-list form strong inset dividers class="margin-vertical-half" v-else-if="!loading && !isQuickEntryMode">
            <f7-list-input
                type="text"
                autocomplete="off"
                clear-button
                :label="tt('Template Name')"
                :placeholder="tt('Template Name')"
                v-model:value="transaction.name"
                v-if="pageTypeAndMode?.type === TransactionEditPageType.Template && transaction instanceof TransactionTemplate"
            ></f7-list-input>

            <f7-list-item
                class="transaction-edit-amount"
                link="#" no-chevron
                :class="sourceAmountClass"
                :header="sourceAmountTitle"
                :title="getDisplayAmount(parseBigDecimal(transaction.sourceAmount), transaction.hideAmount, sourceAccountCurrency)"
                @click="showSourceAmountSheet = true"
            >
                <number-pad-sheet :min-value="TRANSACTION_MIN_AMOUNT"
                                  :max-value="TRANSACTION_MAX_AMOUNT"
                                  :currency="sourceAccountCurrency"
                                  v-model:show="showSourceAmountSheet"
                                  v-model="transaction.sourceAmount"
                ></number-pad-sheet>
            </f7-list-item>

            <f7-list-item
                class="transaction-edit-amount text-color-primary"
                link="#" no-chevron
                :class="destinationAmountClass"
                :header="transferInAmountTitle"
                :title="getDisplayAmount(parseBigDecimal(transaction.destinationAmount), transaction.hideAmount, destinationAccountCurrency)"
                @click="showDestinationAmountSheet = true"
                v-if="transaction.type === TransactionType.Transfer"
            >
                <number-pad-sheet :min-value="TRANSACTION_MIN_AMOUNT"
                                  :max-value="TRANSACTION_MAX_AMOUNT"
                                  :currency="destinationAccountCurrency"
                                  v-model:show="showDestinationAmountSheet"
                                  v-model="transaction.destinationAmount"
                ></number-pad-sheet>
            </f7-list-item>

            <f7-list-item
                class="list-item-with-header-and-title list-item-title-hide-overflow"
                key="expenseCategorySelection"
                link="#" no-chevron
                :class="{ 'disabled': !hasVisibleExpenseCategories, 'readonly': mode === TransactionEditPageMode.View }"
                :header="tt('Category')"
                @click="showCategorySheet = true"
                v-if="transaction.type === TransactionType.Expense"
            >
                <template #title>
                    <div class="list-item-custom-title" v-if="hasVisibleExpenseCategories">
                        <span>{{ getTransactionPrimaryCategoryName(transaction.expenseCategoryId, allCategories[CategoryType.Expense]) }}</span>
                        <f7-icon class="category-separate-icon icon-with-direction" f7="chevron_right"></f7-icon>
                        <span>{{ getTransactionSecondaryCategoryName(transaction.expenseCategoryId, allCategories[CategoryType.Expense]) }}</span>
                    </div>
                    <div class="list-item-custom-title" v-else-if="!hasVisibleExpenseCategories">
                        <span>{{ tt('None') }}</span>
                    </div>
                </template>
            </f7-list-item>

            <f7-list-item
                class="list-item-with-header-and-title list-item-title-hide-overflow"
                key="incomeCategorySelection"
                link="#" no-chevron
                :class="{ 'disabled': !hasVisibleIncomeCategories, 'readonly': mode === TransactionEditPageMode.View }"
                :header="tt('Category')"
                @click="showCategorySheet = true"
                v-if="transaction.type === TransactionType.Income"
            >
                <template #title>
                    <div class="list-item-custom-title" v-if="hasVisibleIncomeCategories">
                        <span>{{ getTransactionPrimaryCategoryName(transaction.incomeCategoryId, allCategories[CategoryType.Income]) }}</span>
                        <f7-icon class="category-separate-icon icon-with-direction" f7="chevron_right"></f7-icon>
                        <span>{{ getTransactionSecondaryCategoryName(transaction.incomeCategoryId, allCategories[CategoryType.Income]) }}</span>
                    </div>
                    <div class="list-item-custom-title" v-else-if="!hasVisibleIncomeCategories">
                        <span>{{ tt('None') }}</span>
                    </div>
                </template>
            </f7-list-item>

            <f7-list-item
                class="list-item-with-header-and-title list-item-title-hide-overflow"
                key="transferCategorySelection"
                link="#" no-chevron
                :class="{ 'disabled': !hasVisibleTransferCategories, 'readonly': mode === TransactionEditPageMode.View }"
                :header="tt('Category')"
                @click="showCategorySheet = true"
                v-if="transaction.type === TransactionType.Transfer"
            >
                <template #title>
                    <div class="list-item-custom-title" v-if="hasVisibleTransferCategories">
                        <span>{{ getTransactionPrimaryCategoryName(transaction.transferCategoryId, allCategories[CategoryType.Transfer]) }}</span>
                        <f7-icon class="category-separate-icon icon-with-direction" f7="chevron_right"></f7-icon>
                        <span>{{ getTransactionSecondaryCategoryName(transaction.transferCategoryId, allCategories[CategoryType.Transfer]) }}</span>
                    </div>
                    <div class="list-item-custom-title" v-else-if="!hasVisibleTransferCategories">
                        <span>{{ tt('None') }}</span>
                    </div>
                </template>
            </f7-list-item>

            <f7-list-item
                class="list-item-with-header-and-title"
                link="#" no-chevron
                :class="{ 'disabled': !allVisibleAccounts.length || (mode === TransactionEditPageMode.Edit && transaction.type === TransactionType.ModifyBalance), 'readonly': mode === TransactionEditPageMode.View }"
                :header="tt(sourceAccountTitle)"
                :title="sourceAccountName"
                @click="showSourceAccountSheet = true"
            >
            </f7-list-item>

            <f7-list-item
                class="list-item-with-header-and-title"
                link="#" no-chevron
                :class="{ 'disabled': !allVisibleAccounts.length, 'readonly': mode === TransactionEditPageMode.View }"
                :header="tt('Destination Account')"
                :title="destinationAccountName"
                v-if="transaction.type === TransactionType.Transfer"
                @click="showDestinationAccountSheet = true"
            >
            </f7-list-item>

            <f7-list-item v-if="isAddingCategorizedTransaction"
                          link="#"
                          :title="tt('Transaction Templates')"
                          aria-haspopup="dialog"
                          @click.prevent="openTransactionTemplatePicker">
            </f7-list-item>

            <f7-list-item
                class="list-item-with-header-and-title"
                link="#" no-chevron
                :class="{ 'readonly': mode === TransactionEditPageMode.View }"
                header="商家"
                :title="selectedMerchantName || tt('None')"
                @click="showMerchantPopup = true"
            >
            </f7-list-item>

            <f7-list-item
                class="transaction-edit-datetime list-item-with-header-and-title"
                link="#" no-chevron
                :class="{ 'disabled': mode === TransactionEditPageMode.Edit && transaction.type === TransactionType.ModifyBalance, 'readonly': mode === TransactionEditPageMode.View && transaction.utcOffset === currentTimezoneOffsetMinutes }"
                v-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction"
            >
                <template #header>
                    <div class="transaction-edit-datetime-header" @click="showDateTimeDialog('time')">{{ tt('Transaction Time') }}</div>
                </template>
                <template #title>
                    <div class="transaction-edit-datetime-title">
                        <div @click="showDateTimeDialog('date')">{{ transactionDisplayDate }}</div>&nbsp;<div class="transaction-edit-datetime-time" @click="showDateTimeDialog('time')">{{ transactionDisplayTime }}</div>
                    </div>
                </template>
            </f7-list-item>

            <f7-list-item
                class="list-item-with-header-and-title"
                link="#" no-chevron
                :class="{ 'readonly': mode === TransactionEditPageMode.View }"
                :header="tt('Scheduled Transaction Frequency')"
                :title="transactionDisplayScheduledFrequency"
                @click="showTransactionScheduledFrequencySheet = true"
                v-if="pageTypeAndMode?.type === TransactionEditPageType.Template && transaction instanceof TransactionTemplate && transaction.templateType === TemplateType.Schedule.type"
            >
                <schedule-frequency-sheet v-model:show="showTransactionScheduledFrequencySheet"
                                          v-model:type="transaction.scheduledFrequencyType"
                                          v-model="transaction.scheduledFrequency">
                </schedule-frequency-sheet>
            </f7-list-item>

            <f7-list-item
                class="transaction-edit-datetime list-item-with-header-and-title"
                link="#" no-chevron
                :class="{ 'readonly': mode === TransactionEditPageMode.View }"
                :header="tt('Start Date')"
                :title="transactionDisplayScheduledStartDate"
                @click="showScheduledStartDateSheet = true"
                v-if="pageTypeAndMode?.type === TransactionEditPageType.Template && transaction instanceof TransactionTemplate && transaction.templateType === TemplateType.Schedule.type"
            >
                <date-selection-sheet v-model:show="showScheduledStartDateSheet"
                                      v-model="transaction.scheduledStartDate">
                </date-selection-sheet>
            </f7-list-item>

            <f7-list-item
                class="transaction-edit-datetime list-item-with-header-and-title"
                link="#" no-chevron
                :class="{ 'readonly': mode === TransactionEditPageMode.View }"
                :header="tt('End Date')"
                :title="transactionDisplayScheduledEndDate"
                @click="showScheduledEndDateSheet = true"
                v-if="pageTypeAndMode?.type === TransactionEditPageType.Template && transaction instanceof TransactionTemplate && transaction.templateType === TemplateType.Schedule.type"
            >
                <date-selection-sheet v-model:show="showScheduledEndDateSheet"
                                      v-model="transaction.scheduledEndDate">
                </date-selection-sheet>
            </f7-list-item>

            <f7-list-item
                :no-chevron="mode === TransactionEditPageMode.View"
                link="#"
                class="list-item-with-header-and-title list-item-title-hide-overflow list-item-no-item-after"
                :class="{ 'disabled': mode === TransactionEditPageMode.Edit && transaction.type === TransactionType.ModifyBalance, 'readonly': mode === TransactionEditPageMode.View }"
                :header="tt('Transaction Timezone')"
                v-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction || (pageTypeAndMode?.type === TransactionEditPageType.Template && transaction instanceof TransactionTemplate && transaction.templateType === TemplateType.Schedule.type)"
                @click="showTimezonePopup = true"
            >
                <template #title>
                    <f7-block class="list-item-custom-title no-padding no-margin">
                        <span>{{ `(${transactionDisplayTimezone})` }}</span>
                        <span class="transaction-edit-timezone-name" v-if="transaction.timeZone || transaction.timeZone === ''">{{ transactionDisplayTimezoneName }}</span>
                        <span class="transaction-edit-timezone-name" v-else-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction && !transaction.timeZone && transaction.timeZone !== ''">{{ transactionTimezoneTimeDifference }}</span>
                    </f7-block>
                </template>
            </f7-list-item>

            <f7-list-item
                link="#" no-chevron
                class="list-item-with-header-and-title list-item-title-hide-overflow"
                :class="{ 'readonly': mode === TransactionEditPageMode.View && !transaction.geoLocation }"
                :header="tt('Geographic Location')"
                @click="showGeoLocationActionSheet = true"
                v-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction"
            >
                <template #title>
                    <f7-block class="list-item-custom-title no-padding no-margin">
                        <span v-if="transaction.geoLocation">{{ `(${formatCoordinate(transaction.geoLocation)})` }}</span>
                        <span v-else-if="!transaction.geoLocation">{{ geoLocationStatusInfo }}</span>
                    </f7-block>
                </template>
            </f7-list-item>

            <f7-list-item
                link="#" no-chevron
                :class="{ 'readonly': mode === TransactionEditPageMode.View }"
                :header="tt('Tags')"
                @click="showTransactionTagSheet = true"
            >
                <template #footer>
                    <f7-block class="margin-top-half no-padding no-margin" v-if="normalTagIds.length">
                        <f7-chip media-text-color="var(--f7-chip-text-color)" class="transaction-edit-tag"
                                 :text="allTagsMap[tagId]?.name ?? ''"
                                 :key="tagId"
                                 v-for="tagId in normalTagIds">
                            <template #media>
                                <f7-icon f7="number"></f7-icon>
                            </template>
                        </f7-chip>
                    </f7-block>
                    <f7-block class="margin-top-half no-padding no-margin" v-else>
                        <f7-chip class="transaction-edit-tag" :text="tt('None')">
                        </f7-chip>
                    </f7-block>
                </template>
            </f7-list-item>

            <f7-list-item
                link="#" no-chevron
                :header="tt('Pictures')"
                v-if="showTransactionPictures || (transaction.pictures && transaction.pictures.length > 0)"
            >
                <template #footer>
                    <f7-block class="margin-top-half no-padding no-margin" :class="{ 'readonly': submitting || uploadingPicture || removingPictureId }">
                        <swiper-container
                            :pagination="false"
                            :space-between="10"
                            :slides-per-view="'auto'"
                            class="transaction-pictures"
                        >
                            <swiper-slide class="transaction-picture-container" :key="picIdx"
                                          v-for="(pictureInfo, picIdx) in transaction.pictures"
                                          @click="viewOrRemovePicture(pictureInfo)">
                                <div class="transaction-picture">
                                    <div class="display-flex justify-content-center align-items-center transaction-picture-control-backdrop"
                                         v-if="mode === TransactionEditPageMode.Add || mode === TransactionEditPageMode.Edit">
                                        <f7-icon class="picture-control-icon picture-remove-icon" f7="trash" :aria-label="tt('Remove Picture')" v-if="pictureInfo.pictureId !== removingPictureId"></f7-icon>
                                        <f7-preloader color="white" :size="28" v-if="pictureInfo.pictureId === removingPictureId" />
                                    </div>
                                    <image-box style="height: 100%" alt="picture" :src="getTransactionPictureUrl(pictureInfo)">
                                        <template #error>
                                            {{ tt('Failed to load image, please check whether the config "domain" and "root_url" are set correctly.') }}
                                        </template>
                                    </image-box>
                                </div>
                            </swiper-slide>
                            <swiper-slide @click="showOpenPictureDialog" v-if="canAddTransactionPicture">
                                <div class="display-flex justify-content-center align-items-center transaction-picture transaction-picture-add">
                                    <f7-icon class="picture-control-icon" f7="plus" :aria-label="tt('Add Picture')" v-if="!uploadingPicture"></f7-icon>
                                    <f7-preloader :size="28" v-if="uploadingPicture" />
                                </div>
                            </swiper-slide>
                        </swiper-container>
                    </f7-block>
                </template>
            </f7-list-item>

            <f7-list-input
                type="textarea"
                class="transaction-edit-comment"
                style="height: auto"
                autocomplete="off"
                :class="{ 'readonly': mode === TransactionEditPageMode.View }"
                :label="transactionDescriptionTitle"
                :placeholder="mode !== TransactionEditPageMode.View ? tt('Your transaction description (optional)') : ''"
                v-textarea-auto-size
                v-model:value="transaction.comment"
            ></f7-list-input>
        </f7-list>

        <template v-if="!loading">
            <tree-view-selection-sheet primary-key-field="id" primary-title-field="name"
                                       primary-icon-field="icon" primary-icon-type-field="iconType" primary-icon-type="category" primary-color-field="color"
                                       primary-hidden-field="hidden" primary-sub-items-field="subCategories"
                                       secondary-key-field="id" secondary-value-field="id" secondary-title-field="name"
                                       secondary-icon-field="icon" secondary-icon-type-field="iconType" secondary-icon-type="category" secondary-color-field="color"
                                       secondary-hidden-field="hidden"
                                       :enable-filter="true" :filter-placeholder="tt('Find category')" :filter-no-items-text="tt('No available category')"
                                       :items="allCategories[CategoryType.Expense]"
                                       v-model:show="showCategorySheet"
                                       v-model="transaction.expenseCategoryId"
                                       v-if="!isQuickEntryMode && mode !== TransactionEditPageMode.View && transaction.type === TransactionType.Expense">
            </tree-view-selection-sheet>
            <tree-view-selection-sheet primary-key-field="id" primary-title-field="name"
                                       primary-icon-field="icon" primary-icon-type-field="iconType" primary-icon-type="category" primary-color-field="color"
                                       primary-hidden-field="hidden" primary-sub-items-field="subCategories"
                                       secondary-key-field="id" secondary-value-field="id" secondary-title-field="name"
                                       secondary-icon-field="icon" secondary-icon-type-field="iconType" secondary-icon-type="category" secondary-color-field="color"
                                       secondary-hidden-field="hidden"
                                       :enable-filter="true" :filter-placeholder="tt('Find category')" :filter-no-items-text="tt('No available category')"
                                       :items="allCategories[CategoryType.Income]"
                                       v-model:show="showCategorySheet"
                                       v-model="transaction.incomeCategoryId"
                                       v-if="!isQuickEntryMode && mode !== TransactionEditPageMode.View && transaction.type === TransactionType.Income">
            </tree-view-selection-sheet>
            <tree-view-selection-sheet primary-key-field="id" primary-title-field="name"
                                       primary-icon-field="icon" primary-icon-type-field="iconType" primary-icon-type="category" primary-color-field="color"
                                       primary-hidden-field="hidden" primary-sub-items-field="subCategories"
                                       secondary-key-field="id" secondary-value-field="id" secondary-title-field="name"
                                       secondary-icon-field="icon" secondary-icon-type-field="iconType" secondary-icon-type="category" secondary-color-field="color"
                                       secondary-hidden-field="hidden"
                                       :enable-filter="true" :filter-placeholder="tt('Find category')" :filter-no-items-text="tt('No available category')"
                                       :items="allCategories[CategoryType.Transfer]"
                                       v-model:show="showCategorySheet"
                                       v-model="transaction.transferCategoryId"
                                       v-if="!isQuickEntryMode && mode !== TransactionEditPageMode.View && transaction.type === TransactionType.Transfer">
            </tree-view-selection-sheet>

            <account-picker-popup :title="tt(sourceAccountTitle)"
                                  v-model:show="showSourceAccountSheet"
                                  v-model="transaction.sourceAccountId"
                                  @add-account="onAddAccount"
                                  v-if="isQuickEntryMode">
            </account-picker-popup>

            <account-picker-popup :title="tt('Destination Account')"
                                  v-model:show="showDestinationAccountSheet"
                                  v-model="transaction.destinationAccountId"
                                  @add-account="onAddAccount"
                                  v-if="isQuickEntryMode && transaction.type === TransactionType.Transfer">
            </account-picker-popup>

            <merchant-picker-popup v-model:show="showMerchantPopup"
                                   v-model="selectedMerchantId"
                                   :recommended-merchant-ids="recommendedMerchantIds"
                                   v-if="mode !== TransactionEditPageMode.View">
            </merchant-picker-popup>

            <two-column-list-item-selection-sheet primary-key-field="id" primary-value-field="category"
                                                  primary-title-field="name" primary-footer-field="displayBalance"
                                                  primary-icon-field="icon" primary-icon-type-field="iconType" primary-icon-type="account"
                                                  primary-sub-items-field="accounts"
                                                  :primary-title-i18n="true"
                                                  secondary-key-field="id" secondary-value-field="id"
                                                  secondary-title-field="name" secondary-footer-field="displayBalance"
                                                  secondary-icon-field="icon" secondary-icon-type-field="iconType" secondary-icon-type="account" secondary-color-field="color"
                                                  :enable-filter="true" :filter-placeholder="tt('Find account')" :filter-no-items-text="tt('No available account')"
                                                  :items="allVisibleCategorizedAccounts"
                                                  v-model:show="showSourceAccountSheet"
                                                  v-model="transaction.sourceAccountId"
                                                  v-if="!isQuickEntryMode && mode !== TransactionEditPageMode.View">
            </two-column-list-item-selection-sheet>

            <two-column-list-item-selection-sheet primary-key-field="id" primary-value-field="category"
                                                  primary-title-field="name" primary-footer-field="displayBalance"
                                                  primary-icon-field="icon" primary-icon-type-field="iconType" primary-icon-type="account"
                                                  primary-sub-items-field="accounts"
                                                  :primary-title-i18n="true"
                                                  secondary-key-field="id" secondary-value-field="id"
                                                  secondary-title-field="name" secondary-footer-field="displayBalance"
                                                  secondary-icon-field="icon" secondary-icon-type-field="iconType" secondary-icon-type="account" secondary-color-field="color"
                                                  :enable-filter="true" :filter-placeholder="tt('Find account')" :filter-no-items-text="tt('No available account')"
                                                  :items="allVisibleCategorizedAccounts"
                                                  v-model:show="showDestinationAccountSheet"
                                                  v-model="transaction.destinationAccountId"
                                                  v-if="!isQuickEntryMode && mode !== TransactionEditPageMode.View && transaction.type === TransactionType.Transfer">
            </two-column-list-item-selection-sheet>

            <date-time-selection-sheet :init-mode="transactionDateTimeSheetMode"
                                       :timezone-utc-offset="transaction.utcOffset"
                                       :model-value="transaction.time"
                                       v-model:show="showTransactionDateTimeSheet"
                                       @update:model-value="updateTransactionTime"
                                       v-if="mode !== TransactionEditPageMode.View && pageTypeAndMode?.type === TransactionEditPageType.Transaction">
            </date-time-selection-sheet>

            <list-item-selection-popup value-type="item"
                                       key-field="name" value-field="name"
                                       title-field="displayNameWithUtcOffset"
                                       :title="tt('Transaction Timezone')"
                                       :enable-filter="true"
                                       :filter-placeholder="tt('Timezone')"
                                       :filter-no-items-text="tt('No results')"
                                       :items="allTimezones"
                                       :model-value="transaction.timeZone"
                                       v-model:show="showTimezonePopup"
                                       @update:model-value="updateTransactionTimezone"
                                       v-if="mode !== TransactionEditPageMode.View && (pageTypeAndMode?.type === TransactionEditPageType.Transaction || (pageTypeAndMode?.type === TransactionEditPageType.Template && transaction instanceof TransactionTemplate && transaction.templateType === TemplateType.Schedule.type))">
            </list-item-selection-popup>

            <map-sheet :readonly="mode === TransactionEditPageMode.View"
                       v-model="transaction.geoLocation"
                       v-model:set-geo-location-by-click-map="setGeoLocationByClickMap"
                       v-model:show="showGeoLocationMapSheet"
                       v-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction && (mode !== TransactionEditPageMode.View || !!transaction.geoLocation)">
            </map-sheet>

            <transaction-tag-selection-sheet :allow-add-new-tag="true" :enable-filter="true"
                                             :exclude-group-ids="merchantGroupId ? [merchantGroupId] : []"
                                             :recommended-tag-ids="isAddingCategorizedTransaction ? recommendedTagIds : undefined"
                                             v-model:show="showTransactionTagSheet"
                                             v-model="transaction.tagIds"
                                             v-if="mode !== TransactionEditPageMode.View">
            </transaction-tag-selection-sheet>
        </template>

        <transaction-template-picker v-if="isAddingCategorizedTransaction"
                                     v-model:show="showTransactionTemplatePicker"
                                     @select="applyTransactionTemplate"
                                     @add="openAddTransactionTemplate" />

        <f7-actions close-by-outside-click close-on-escape :opened="showGeoLocationActionSheet" @actions:closed="showGeoLocationActionSheet = false">
            <f7-actions-group>
                <f7-actions-button v-if="mode !== TransactionEditPageMode.View" @click="updateGeoLocation(true)">{{ tt('Update Geographic Location') }}</f7-actions-button>
                <f7-actions-button v-if="mode !== TransactionEditPageMode.View" @click="clearGeoLocation">{{ tt('Clear Geographic Location') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group v-if="!!getMapProvider()">
                <f7-actions-button :class="{ 'disabled': !transaction.geoLocation }" @click="setGeoLocationByClickMap = false; showGeoLocationMapSheet = true">{{ tt('Show on the map') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group>
                <f7-actions-button bold close>{{ tt('Cancel') }}</f7-actions-button>
            </f7-actions-group>
        </f7-actions>

        <f7-actions close-by-outside-click close-on-escape :opened="showMoreActionSheet" @actions:closed="showMoreActionSheet = false">
            <f7-actions-group v-if="mode !== TransactionEditPageMode.View && pageTypeAndMode?.type === TransactionEditPageType.Transaction && isTransactionFromAITextRecognitionEnabled()">
                <f7-actions-button @click="recognizeFromClipboard">{{ tt('AI Clipboard Text Recognition') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group v-if="mode !== TransactionEditPageMode.View && transaction.type === TransactionType.Transfer">
                <f7-actions-button @click="swapTransactionData(true, false)">{{ tt('Swap Account') }}</f7-actions-button>
                <f7-actions-button @click="swapTransactionData(false, true)">{{ tt('Swap Amount') }}</f7-actions-button>
                <f7-actions-button @click="swapTransactionData(true, true)">{{ tt('Swap Account and Amount') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group v-if="mode !== TransactionEditPageMode.View">
                <f7-actions-button v-if="isSupportClipboard && !isiOS()" @click="pasteAmount('sourceAmount')">{{ tt('Paste Amount') }}</f7-actions-button>
                <f7-actions-button v-if="isSupportClipboard && !isiOS() && transaction.type === TransactionType.Transfer" @click="pasteAmount('destinationAmount')">{{ tt('Paste Destination Amount') }}</f7-actions-button>
                <f7-actions-button v-if="transaction.hideAmount" @click="transaction.hideAmount = false">{{ tt('Show Amount') }}</f7-actions-button>
                <f7-actions-button v-if="!transaction.hideAmount" @click="transaction.hideAmount = true">{{ tt('Hide Amount') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group v-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction && (mode === TransactionEditPageMode.Add || mode === TransactionEditPageMode.Edit) && isTransactionPicturesEnabled() && !showTransactionPictures">
                <f7-actions-button @click="showTransactionPictures = true">{{ tt('Add Picture') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group v-if="pageTypeAndMode?.type === TransactionEditPageType.Transaction && mode === TransactionEditPageMode.View && transaction.type !== TransactionType.ModifyBalance">
                <f7-actions-button @click="duplicate(false, false)">{{ tt('Duplicate') }}</f7-actions-button>
                <f7-actions-button @click="duplicate(true, false)">{{ tt('Duplicate (With Time)') }}</f7-actions-button>
                <f7-actions-button @click="duplicate(false, true)" v-if="transaction.geoLocation">{{ tt('Duplicate (With Geographic Location)') }}</f7-actions-button>
                <f7-actions-button @click="duplicate(true, true)" v-if="transaction.geoLocation">{{ tt('Duplicate (With Time and Geographic Location)') }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group v-if="canUseQuickEntryMode">
                <f7-actions-button @click="toggleQuickEntryMode">{{ quickEntryEnabled ? '切換傳統表單模式' : '切換快速記帳模式' }}</f7-actions-button>
            </f7-actions-group>
            <f7-actions-group>
                <f7-actions-button bold close>{{ tt('Cancel') }}</f7-actions-button>
            </f7-actions-group>
        </f7-actions>

        <template #fixed v-if="!isQuickEntryMode && (quickSaveButtonStyleType === TransactionQuickSaveButtonStyle.BottomLeftFloating.type || quickSaveButtonStyleType === TransactionQuickSaveButtonStyle.BottomCenterFloating.type || quickSaveButtonStyleType === TransactionQuickSaveButtonStyle.BottomRightFloating.type)">
            <f7-fab id="quick-save-button" :class="{ 'disabled': inputIsEmpty || submitting || recognizing }" :position="quickSaveButtonFloatingPosition"
                    :text="tt(quickSaveButtonTitle)"
                    @click="quickSave" v-if="mode !== TransactionEditPageMode.View">
            </f7-fab>
        </template>

        <f7-toolbar id="quick-save-button" class="compact-tabbar" tabbar bottom v-if="!isQuickEntryMode && quickSaveButtonStyleType === TransactionQuickSaveButtonStyle.BottomFixed.type && mode !== TransactionEditPageMode.View">
            <f7-link :class="{ 'disabled': inputIsEmpty || submitting || recognizing }" @click="quickSave">
                <span class="tabbar-primary-link">{{ tt(quickSaveButtonTitle) }}</span>
            </f7-link>
        </f7-toolbar>

        <f7-popover class="quick-save-popover" target-el="#quick-save-button"
                    v-model:opened="showQuickSavePopover">
            <f7-list>
                <f7-list-item link="#" no-chevron popover-close
                              :title="tt(TransactionQuickAddButtonActionType.SaveAndGoBack.name)"
                              @click="save(AfterSaveAction.GoBack)"></f7-list-item>
                <f7-list-item link="#" no-chevron popover-close
                              :title="tt(TransactionQuickAddButtonActionType.SaveAndAddNewTransaction.name)"
                              @click="save(AfterSaveAction.StayWithNewTransaction)"></f7-list-item>
                <f7-list-item link="#" no-chevron popover-close
                              :title="tt(TransactionQuickAddButtonActionType.SaveAndKeepCurrentData.name)"
                              @click="save(AfterSaveAction.StayWithCurrentTransaction)"></f7-list-item>
            </f7-list>
        </f7-popover>

        <a-i-text-recognition-sheet :initial-text="pastedText" v-model:show="showAITextRecognitionSheet" @text:confirm="recognizeText" />
        <f7-photo-browser ref="pictureBrowser" type="popup" navbar-of-text="/"
                          :navbar-show-count="true" :exposition="false"
                          :photos="transactionPictures" :thumbs="transactionThumbs" />
        <input ref="pictureInput" type="file" style="display: none" :accept="`${SUPPORTED_IMAGE_EXTENSIONS};capture=camera`" @change="onUploadPicture($event)" />
    </f7-page>
</template>

<script setup lang="ts">
import { ref, computed, watch, useTemplateRef } from 'vue';
import type { PhotoBrowser, Router } from 'framework7/types';

import InlineNumberPad from '@/components/mobile/InlineNumberPad.vue';
import CategoryIconGrid, { type SuggestedCategoryTileItem } from '@/components/mobile/CategoryIconGrid.vue';
import AccountPickerPopup from '@/components/mobile/AccountPickerPopup.vue';
import MerchantPickerPopup, { MERCHANT_TAG_GROUP_NAME } from '@/components/mobile/MerchantPickerPopup.vue';
import TransactionTemplatePicker from '@/components/mobile/TransactionTemplatePicker.vue';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents, isiOS, showLoading, hideLoading, closeAllDialog } from '@/lib/ui/mobile.ts';
import {
    TransactionEditPageMode,
    TransactionEditPageType,
    GeoLocationStatus,
    AfterSaveAction,
    useTransactionEditPageBase
} from '@/views/base/transactions/TransactionEditPageBase.ts';

import { useSettingsStore } from '@/stores/setting.ts';
import { useUserStore } from '@/stores/user.ts';
import { useAccountsStore } from '@/stores/account.ts';
import { useTransactionCategoriesStore } from '@/stores/transactionCategory.ts';
import { useTransactionTagsStore } from '@/stores/transactionTag.ts';
import { useTransactionsStore } from '@/stores/transaction.ts';
import { useTransactionTemplatesStore } from '@/stores/transactionTemplate.ts';

import { CategoryType } from '@/core/category.ts';
import {
    TransactionType,
    TransactionEditScopeType,
    TransactionQuickSaveButtonStyle,
    TransactionQuickAddButtonActionType
} from '@/core/transaction.ts';
import { ScheduledTemplateFrequencyType, TemplateType } from '@/core/template.ts';
import { KnownFileType } from '@/core/file.ts';
import { KeywordMatchMode } from '@/core/text.ts';

import { TRANSACTION_MAX_AMOUNT, TRANSACTION_MIN_AMOUNT } from '@/consts/transaction.ts';
import { KnownErrorCode } from '@/consts/api.ts';
import { SUPPORTED_IMAGE_EXTENSIONS } from '@/consts/file.ts';

import { TransactionTemplate } from '@/models/transaction_template.ts';
import type { TransactionPictureInfoBasicResponse } from '@/models/transaction_picture_info.ts';
import { Transaction } from '@/models/transaction.ts';
import type { TransactionCategory } from '@/models/transaction_category.ts';

import { isDefined } from '@/lib/common.ts';
import { parseBigDecimal } from '@/lib/numeral.ts';
import {
    getCurrentUnixTime,
    getTimezoneOffset,
    getTimezoneOffsetMinutes,
    parseDateTimeFromUnixTimeWithTimezoneOffset
} from '@/lib/datetime.ts';
import { generateRandomUUID } from '@/lib/misc.ts';
import { getTransactionPrimaryCategoryName, getTransactionSecondaryCategoryName } from '@/lib/category.ts';
import { type SetTransactionOptions, rankTransactionTagIds } from '@/lib/transaction.ts';
import {
    isTransactionFromAITextRecognitionEnabled,
    isTransactionPicturesEnabled,
    getMapProvider
} from '@/lib/server_settings.ts';
import { compressJpgImageByQuality } from '@/lib/ui/common.ts';
import logger from '@/lib/logger.ts';
import services from '@/lib/services.ts';

const props = defineProps<{
    f7route: Router.Route;
    f7router: Router.Router;
    autoUploadPicture?: File;
    autoRecognizeClipboardText?: string;
}>();

const query = props.f7route.query;
const pageTypeAndMode = getPageTypeNameMode();

const {
    tt,
    getWeekdayShortName,
    getMultiMonthAndDayLongNames,
    getMultiMonthdayShortNames,
    getMultiWeekdayLongNames,
    formatDateTimeToLongDate,
    formatDateTimeToLongTime,
    formatDateTimeToShortMonthDay,
    formatDateTimeToShortTime,
    formatGregorianTextualYearMonthDayToLongDate,
    parseAmountFromLocalizedNumerals,
    formatCoordinate
} = useI18n();
const { showAlert, showConfirm, showCancelableLoading, showToast, routeBackOnError } = useI18nUIComponents();

const {
    mode,
    isSupportGeoLocation,
    editId,
    addByTemplateId,
    duplicateFromId,
    clientSessionId,
    loading,
    recognizing,
    submitting,
    submitted,
    uploadingPicture,
    geoLocationStatus,
    setGeoLocationByClickMap,
    transaction,
    numeralSystem,
    currentTimezoneOffsetMinutes,
    defaultCurrency,
    firstDayOfWeek,
    imageUploadQualityType,
    allTimezones,
    allVisibleAccounts,
    allVisibleCategorizedAccounts,
    allCategories,
    allTagsMap,
    firstVisibleAccountId,
    hasVisibleExpenseCategories,
    hasVisibleIncomeCategories,
    hasVisibleTransferCategories,
    canAddTransactionPicture,
    title,
    quickSaveButtonTitle,
    sourceAmountTitle,
    sourceAccountTitle,
    transferInAmountTitle,
    sourceAccountName,
    destinationAccountName,
    sourceAccountCurrency,
    destinationAccountCurrency,
    transactionDisplayTimezone,
    transactionTimezoneTimeDifference,
    geoLocationStatusInfo,
    transactionDescriptionTitle,
    inputEmptyProblemMessage,
    inputIsEmpty,
    setTransactionModel,
    updateTransactionModelFromRecognizedResponse,
    updateTransactionModelByAfterSaveAction,
    updateTransactionTime,
    updateTransactionTimezone,
    swapTransactionData,
    getDisplayAmount,
    getTransactionPictureUrl
} = useTransactionEditPageBase(pageTypeAndMode?.type || TransactionEditPageType.Transaction, pageTypeAndMode?.mode, query['type'] ? parseInt(query['type']) : undefined);

const isSupportClipboard = !!navigator.clipboard;

const settingsStore = useSettingsStore();
const userStore = useUserStore();
const accountsStore = useAccountsStore();
const transactionCategoriesStore = useTransactionCategoriesStore();
const transactionTagsStore = useTransactionTagsStore();
const transactionsStore = useTransactionsStore();
const transactionTemplatesStore = useTransactionTemplatesStore();

const pictureBrowser = useTemplateRef<PhotoBrowser.PhotoBrowser>('pictureBrowser');
const pictureInput = useTemplateRef<HTMLInputElement>('pictureInput');
const inlineNumberPad = useTemplateRef<InstanceType<typeof InlineNumberPad>>('inlineNumberPad');
const quickCommentInput = useTemplateRef<HTMLTextAreaElement>('quickCommentInput');

const QUICK_ENTRY_STORAGE_KEY = 'ebk_mobile_quick_entry_mode';
const RECENT_CATEGORIES_STORAGE_KEY = 'ebk_moze_recent_categories_v1';
const quickEntryEnabled = ref<boolean>(localStorage.getItem(QUICK_ENTRY_STORAGE_KEY) !== 'false');
const activeAmountField = ref<'source' | 'destination'>('source');
const numpadExpression = ref<string>('');
const isCommentFocused = ref<boolean>(false);
const showQuickEntryAdvanced = ref<boolean>(false);
const showInlineNumpad = ref<boolean>(
    query['autoNumpad'] === 'true' || pageTypeAndMode?.mode === TransactionEditPageMode.Add
);
const showMerchantPopup = ref<boolean>(false);
const mozeCategoryTab = ref<'suggested' | 'type'>(
    pageTypeAndMode?.mode === TransactionEditPageMode.Add ? 'suggested' : 'type'
);

function loadRecentCategoryCounts(): Record<string, number> {
    try {
        const raw = localStorage.getItem(RECENT_CATEGORIES_STORAGE_KEY);
        if (!raw) {
            return {};
        }
        const parsed = JSON.parse(raw);
        return typeof parsed === 'object' && parsed !== null ? parsed : {};
    } catch {
        return {};
    }
}

const localRecentCategoryCounts = ref<Record<string, number>>(loadRecentCategoryCounts());

function recordRecentCategory(categoryId: string): void {
    if (!categoryId) {
        return;
    }

    const updated = { ...localRecentCategoryCounts.value };
    updated[categoryId] = (updated[categoryId] ?? 0) + 10;
    localRecentCategoryCounts.value = updated;

    try {
        localStorage.setItem(RECENT_CATEGORIES_STORAGE_KEY, JSON.stringify(updated));
    } catch {
        // ignore storage quota errors
    }
}

const canUseQuickEntryMode = computed<boolean>(() => {
    return pageTypeAndMode?.type === TransactionEditPageType.Transaction
        && (mode.value === TransactionEditPageMode.Add || mode.value === TransactionEditPageMode.Edit)
        && transaction.value.type !== TransactionType.ModifyBalance;
});

const isQuickEntryMode = computed<boolean>(() => {
    return canUseQuickEntryMode.value && quickEntryEnabled.value;
});

const showTransactionTemplatePicker = ref(false);
const isAddingCategorizedTransaction = computed(() => !loading.value
    && pageTypeAndMode?.type === TransactionEditPageType.Transaction
    && mode.value === TransactionEditPageMode.Add
    && transaction.value.type !== TransactionType.ModifyBalance);
let initialTemplateFields = '';
let hasRestoredDraft = false;

function openTransactionTemplatePicker(): void {
    blurQuickComment();
    showTransactionTemplatePicker.value = true;
}

function openAddTransactionTemplate(): void {
    props.f7router.navigate(`/template/add?templateType=${TemplateType.Normal.type}`);
}

function applyTransactionTemplate(template: TransactionTemplate): void {
    if (!isAddingCategorizedTransaction.value || submitting.value || recognizing.value) {
        return;
    }

    const apply = (): void => {
        setTransactionModel(template, undefined, false);
        activeAmountField.value = 'source';
        inlineNumberPad.value?.syncFromValue(transaction.value.sourceAmount);
        numpadExpression.value = '';
        initialTemplateFields = JSON.stringify(transaction.value.toTransactionDraft());
        hasRestoredDraft = false;
    };

    if (hasRestoredDraft || numpadExpression.value || JSON.stringify(transaction.value.toTransactionDraft()) !== initialTemplateFields) {
        showConfirm('Replace the current transaction details with this template?', apply);
    } else {
        apply();
    }
}

const activeAmountCurrency = computed<string>(() => {
    if (transaction.value.type === TransactionType.Transfer && activeAmountField.value === 'destination') {
        return destinationAccountCurrency.value;
    }

    return sourceAccountCurrency.value;
});

const activeAmountModel = computed<number>({
    get: () => {
        if (transaction.value.type === TransactionType.Transfer && activeAmountField.value === 'destination') {
            return transaction.value.destinationAmount;
        }

        return transaction.value.sourceAmount;
    },
    set: (value: number) => {
        if (transaction.value.type === TransactionType.Transfer && activeAmountField.value === 'destination') {
            transaction.value.destinationAmount = value;
        } else {
            transaction.value.sourceAmount = value;
        }
    }
});

const hasVisibleCurrentCategories = computed<boolean>(() => {
    if (transaction.value.type === TransactionType.Expense) {
        return hasVisibleExpenseCategories.value;
    } else if (transaction.value.type === TransactionType.Income) {
        return hasVisibleIncomeCategories.value;
    } else if (transaction.value.type === TransactionType.Transfer) {
        return hasVisibleTransferCategories.value;
    }

    return false;
});

const currentCategoryId = computed<string>(() => {
    if (transaction.value.type === TransactionType.Expense) {
        return transaction.value.expenseCategoryId;
    } else if (transaction.value.type === TransactionType.Income) {
        return transaction.value.incomeCategoryId;
    } else if (transaction.value.type === TransactionType.Transfer) {
        return transaction.value.transferCategoryId;
    }

    return '';
});

const currentTypeCategories = computed<TransactionCategory[]>(() => {
    if (transaction.value.type === TransactionType.Expense) {
        return allCategories.value[CategoryType.Expense] ?? [];
    } else if (transaction.value.type === TransactionType.Income) {
        return allCategories.value[CategoryType.Income] ?? [];
    } else if (transaction.value.type === TransactionType.Transfer) {
        return allCategories.value[CategoryType.Transfer] ?? [];
    }

    return [];
});

const recentCategoryScores = computed<Record<string, number>>(() => {
    const scores: Record<string, number> = { ...localRecentCategoryCounts.value };

    for (const monthList of transactionsStore.transactions) {
        if (!monthList.items) {
            continue;
        }
        for (const item of monthList.items) {
            if (item.categoryId) {
                scores[item.categoryId] = (scores[item.categoryId] ?? 0) + 1;
            }
        }
    }

    return scores;
});

const suggestedCategoryItems = computed<SuggestedCategoryTileItem[]>(() => {
    const scores = recentCategoryScores.value;
    const items: SuggestedCategoryTileItem[] = [];
    let idx = 0;

    const typeEntries: Array<{ catType: CategoryType; txType: TransactionType }> = [
        { catType: CategoryType.Expense, txType: TransactionType.Expense },
        { catType: CategoryType.Income, txType: TransactionType.Income },
        { catType: CategoryType.Transfer, txType: TransactionType.Transfer }
    ];

    for (const entry of typeEntries) {
        const primaries = allCategories.value[entry.catType] ?? [];
        for (const primary of primaries) {
            if (primary.hidden || !primary.subCategories) {
                continue;
            }
            for (const sub of primary.subCategories) {
                if (sub.hidden) {
                    continue;
                }
                items.push({
                    id: sub.id,
                    name: sub.name,
                    parentName: primary.name,
                    icon: sub.icon || primary.icon || '1',
                    color: sub.color || primary.color || '5b7699',
                    type: entry.txType,
                    score: scores[sub.id] ?? 0,
                    originalIndex: idx++
                });
            }
        }
    }

    items.sort((a, b) => {
        if (b.score !== a.score) {
            return b.score - a.score;
        }
        return a.originalIndex - b.originalIndex;
    });

    return items;
});

function onMozeTypeTabClick(type: TransactionType): void {
    mozeCategoryTab.value = 'type';
    onTransactionTypeChange(type);
}

function onSuggestedCategorySelect(item: SuggestedCategoryTileItem): void {
    if (transaction.value.type !== item.type) {
        onTransactionTypeChange(item.type as TransactionType);
    }

    onQuickCategorySelect(item.id);
}

function getCurrentCategoryType(): CategoryType {
    if (transaction.value.type === TransactionType.Income) {
        return CategoryType.Income;
    } else if (transaction.value.type === TransactionType.Transfer) {
        return CategoryType.Transfer;
    }
    return CategoryType.Expense;
}

function onCloseQuickEntry(): void {
    if (props.f7router.history.length > 1) {
        props.f7router.back();
    } else {
        props.f7router.navigate('/', {
            reloadCurrent: true,
            clearPreviousHistory: true
        });
    }
}

function onAddAccount(): void {
    props.f7router.navigate('/account/add');
}

function onAddSubCategory(primaryCategory: TransactionCategory): void {
    const categoryType = getCurrentCategoryType();
    props.f7router.navigate(`/category/add?type=${categoryType}&parentId=${primaryCategory.id}&color=${primaryCategory.color}&icon=${primaryCategory.icon}`);
}

function onAddPrimaryCategory(): void {
    const categoryType = getCurrentCategoryType();
    props.f7router.navigate(`/category/add?type=${categoryType}&parentId=0`);
}

function onQuickCategorySelect(categoryId: string): void {
    if (transaction.value.type === TransactionType.Expense) {
        transaction.value.expenseCategoryId = categoryId;
    } else if (transaction.value.type === TransactionType.Income) {
        transaction.value.incomeCategoryId = categoryId;
    } else if (transaction.value.type === TransactionType.Transfer) {
        transaction.value.transferCategoryId = categoryId;
    }

    recordRecentCategory(categoryId);
}

const currentPrimaryCategoryName = computed<string>(() => {
    if (transaction.value.type === TransactionType.Expense) {
        return getTransactionPrimaryCategoryName(transaction.value.expenseCategoryId, allCategories.value[CategoryType.Expense]);
    } else if (transaction.value.type === TransactionType.Income) {
        return getTransactionPrimaryCategoryName(transaction.value.incomeCategoryId, allCategories.value[CategoryType.Income]);
    } else if (transaction.value.type === TransactionType.Transfer) {
        return getTransactionPrimaryCategoryName(transaction.value.transferCategoryId, allCategories.value[CategoryType.Transfer]);
    }

    return '';
});

const currentSecondaryCategoryName = computed<string>(() => {
    if (transaction.value.type === TransactionType.Expense) {
        return getTransactionSecondaryCategoryName(transaction.value.expenseCategoryId, allCategories.value[CategoryType.Expense]);
    } else if (transaction.value.type === TransactionType.Income) {
        return getTransactionSecondaryCategoryName(transaction.value.incomeCategoryId, allCategories.value[CategoryType.Income]);
    } else if (transaction.value.type === TransactionType.Transfer) {
        return getTransactionSecondaryCategoryName(transaction.value.transferCategoryId, allCategories.value[CategoryType.Transfer]);
    }

    return '';
});

const merchantGroupId = computed<string>(() => {
    const group = transactionTagsStore.allTransactionTagGroups.find(
        g => g.name === MERCHANT_TAG_GROUP_NAME || g.name.toLowerCase() === 'merchant'
    );
    return group?.id ?? '';
});

const merchantTagIdsSet = computed<Set<string>>(() => {
    const set = new Set<string>();
    if (!merchantGroupId.value) {
        return set;
    }

    const tags = transactionTagsStore.allTransactionTagsByGroupMap[merchantGroupId.value] ?? [];
    for (const tag of tags) {
        set.add(tag.id);
    }
    return set;
});

const selectedMerchantId = computed<string>({
    get: () => {
        if (!transaction.value.tagIds || merchantTagIdsSet.value.size === 0) {
            return '';
        }

        return transaction.value.tagIds.find(id => merchantTagIdsSet.value.has(id)) ?? '';
    },
    set: (newMerchantId: string) => {
        const filtered = (transaction.value.tagIds ?? []).filter(id => !merchantTagIdsSet.value.has(id));
        if (newMerchantId) {
            filtered.push(newMerchantId);
        }
        transaction.value.tagIds = filtered;
    }
});

const selectedMerchantName = computed<string>(() => {
    if (!selectedMerchantId.value) {
        return '';
    }

    return allTagsMap.value[selectedMerchantId.value]?.name ?? '';
});

const normalTagIds = computed<string[]>(() => {
    if (!transaction.value.tagIds) {
        return [];
    }

    if (merchantTagIdsSet.value.size === 0) {
        return transaction.value.tagIds;
    }

    return transaction.value.tagIds.filter(id => !merchantTagIdsSet.value.has(id));
});

const primaryTagSummary = computed<string>(() => {
    if (normalTagIds.value.length === 0) {
        return '';
    }

    const firstId = normalTagIds.value[0];
    const firstName = firstId ? (allTagsMap.value[firstId]?.name ?? '') : '';

    if (normalTagIds.value.length === 1) {
        return firstName;
    }

    return `${firstName} +${normalTagIds.value.length - 1}`;
});

const mozeDisplayDate = computed<string>(() => {
    const dt = parseDateTimeFromUnixTimeWithTimezoneOffset(transaction.value.time, transaction.value.utcOffset);
    const weekday = getWeekdayShortName(dt.getWeekDay());

    if (isTransactionDateToday.value) {
        return `${tt('Today')} (${weekday})`;
    }
    if (isTransactionDateYesterday.value) {
        return `${tt('Yesterday')} (${weekday})`;
    }

    return `${formatDateTimeToShortMonthDay(dt)} (${weekday})`;
});

const mozeDisplayTime = computed<string>(() => {
    const dt = parseDateTimeFromUnixTimeWithTimezoneOffset(transaction.value.time, transaction.value.utcOffset);
    return formatDateTimeToShortTime(dt);
});

function openInlineNumpad(field: 'source' | 'destination'): void {
    blurQuickComment();
    setActiveAmountField(field);
    showInlineNumpad.value = true;
}

function toggleInlineNumpad(field: 'source' | 'destination'): void {
    if (showInlineNumpad.value && !isCommentFocused.value && activeAmountField.value === field) {
        showInlineNumpad.value = false;
        return;
    }

    openInlineNumpad(field);
}

function isSameDayAsOffset(dayOffset: number): boolean {
    const txDt = parseDateTimeFromUnixTimeWithTimezoneOffset(transaction.value.time, transaction.value.utcOffset);
    const targetDt = parseDateTimeFromUnixTimeWithTimezoneOffset(getCurrentUnixTime() + dayOffset * 86400, transaction.value.utcOffset);

    return txDt.getGregorianCalendarYear() === targetDt.getGregorianCalendarYear()
        && txDt.getGregorianCalendarMonth() === targetDt.getGregorianCalendarMonth()
        && txDt.getGregorianCalendarDay() === targetDt.getGregorianCalendarDay();
}

const isTransactionDateToday = computed<boolean>(() => isSameDayAsOffset(0));
const isTransactionDateYesterday = computed<boolean>(() => isSameDayAsOffset(-1));

function setQuickDate(dayOffset: number): void {
    updateTransactionTime(getCurrentUnixTime() + dayOffset * 86400);
}

function onTransactionTypeChange(type: TransactionType): void {
    transaction.value.type = type;
    activeAmountField.value = 'source';
}

function setActiveAmountField(field: 'source' | 'destination'): void {
    if (activeAmountField.value === field) {
        return;
    }

    if (inlineNumberPad.value && numpadExpression.value) {
        inlineNumberPad.value.evaluateExpression();
    }

    activeAmountField.value = field;
}

function onQuickCommentFocus(): void {
    isCommentFocused.value = true;
}

function onQuickCommentBlur(): void {
    isCommentFocused.value = false;
}

function blurQuickComment(): void {
    quickCommentInput.value?.blur();
    isCommentFocused.value = false;
}

function toggleQuickEntryMode(): void {
    quickEntryEnabled.value = !quickEntryEnabled.value;
    localStorage.setItem(QUICK_ENTRY_STORAGE_KEY, quickEntryEnabled.value ? 'true' : 'false');
}

function saveFromNumpad(afterAction: AfterSaveAction): void {
    if (inlineNumberPad.value && numpadExpression.value) {
        if (!inlineNumberPad.value.evaluateExpression()) {
            return;
        }
    }

    if (currentCategoryId.value) {
        recordRecentCategory(currentCategoryId.value);
    }

    save(afterAction);
}

const loadingError = ref<unknown | null>(null);
const removingPictureId = ref<string | null>(null);
const pastedText = ref<string>('');
const transactionDateTimeSheetMode = ref<string>('time');
const showTimeInDefaultTimezone = ref<boolean>(false);
const showQuickSavePopover = ref<boolean>(false);
const showTimezonePopup = ref<boolean>(false);
const showGeoLocationActionSheet = ref<boolean>(false);
const showMoreActionSheet = ref<boolean>(false);
const showSourceAmountSheet = ref<boolean>(false);
const showDestinationAmountSheet = ref<boolean>(false);
const showCategorySheet = ref<boolean>(false);
const showSourceAccountSheet = ref<boolean>(false);
const showDestinationAccountSheet = ref<boolean>(false);
const showTransactionDateTimeSheet = ref<boolean>(false);
const showTransactionScheduledFrequencySheet = ref<boolean>(false);
const showScheduledStartDateSheet = ref<boolean>(false);
const showScheduledEndDateSheet = ref<boolean>(false);
const showGeoLocationMapSheet = ref<boolean>(false);
const showTransactionTagSheet = ref<boolean>(false);
const categoryTagHistory = new Map<string, string[]>();
const rankedCategoryTagIds = ref<string[]>([]);
const recommendedMerchantIds = computed(() => recommendedCategoryTagIds(true));
const recommendedTagIds = computed(() => recommendedCategoryTagIds(false));

function recommendedCategoryTagIds(merchant: boolean): string[] {
    return rankedCategoryTagIds.value.filter(id => {
        const tag = allTagsMap.value[id];
        return !!tag && !tag.hidden && merchantTagIdsSet.value.has(id) === merchant;
    }).slice(0, 5);
}

watch([
    () => showMerchantPopup.value || showTransactionTagSheet.value,
    currentCategoryId,
    () => transaction.value.type,
    isAddingCategorizedTransaction
], async ([showPicker, categoryId, type, canSuggest], _, onCleanup) => {
    if (!showPicker || !canSuggest || !categoryId || categoryId === '0') {
        rankedCategoryTagIds.value = [];
        return;
    }

    const key = `${type}:${categoryId}`;
    const cached = categoryTagHistory.get(key);
    rankedCategoryTagIds.value = cached ?? [];

    if (cached) {
        return;
    }

    let active = true;
    onCleanup(() => {
        active = false;
    });

    try {
        const { data } = await services.getTransactions({
            maxTime: 0,
            minTime: 0,
            count: 50,
            page: 1,
            withCount: false,
            type,
            categoryIds: categoryId,
            accountIds: '',
            tagFilter: '',
            amountFilter: '',
            keyword: '',
            matchMode: KeywordMatchMode.Default.type
        });

        if (active && data.success && data.result) {
            rankedCategoryTagIds.value = rankTransactionTagIds(data.result.items);
            categoryTagHistory.set(key, rankedCategoryTagIds.value);
        }
    } catch (error) {
        logger.debug('failed to load transaction tag suggestions', error);
    }
});

const showTransactionPictures = ref<boolean>(pageTypeAndMode?.type === TransactionEditPageType.Transaction
    && (pageTypeAndMode?.mode === TransactionEditPageMode.Add || pageTypeAndMode?.mode === TransactionEditPageMode.Edit)
    && settingsStore.appSettings.alwaysShowTransactionPicturesInMobileTransactionEditPage);
const showAITextRecognitionSheet = ref<boolean>(false);

const quickSaveButtonStyleType = computed<number>(() => settingsStore.appSettings.quickSaveButtonStyleInMobileTransactionListPage);
const quickSaveButtonFloatingPosition = computed<string>(() => {
    switch (settingsStore.appSettings.quickSaveButtonStyleInMobileTransactionListPage) {
        case TransactionQuickSaveButtonStyle.BottomLeftFloating.type:
            return 'left-bottom';
        case TransactionQuickSaveButtonStyle.BottomCenterFloating.type:
            return 'center-bottom';
        case TransactionQuickSaveButtonStyle.BottomRightFloating.type:
            return 'right-bottom';
        default:
            return 'right-bottom';
    }
});

const sourceAmountClass = computed<Record<string, boolean>>(() => {
    const classes: Record<string, boolean> = {
        'readonly': mode.value === TransactionEditPageMode.View,
        'text-expense': transaction.value.type === TransactionType.Expense,
        'text-income': transaction.value.type === TransactionType.Income,
        'text-color-primary': transaction.value.type === TransactionType.Transfer
    };

    classes[getFontClassByAmount(transaction.value.sourceAmount)] = true;

    return classes;
});

const destinationAmountClass = computed<Record<string, boolean>>(() => {
    const classes: Record<string, boolean> = {
        'readonly': mode.value === TransactionEditPageMode.View
    };

    classes[getFontClassByAmount(transaction.value.destinationAmount)] = true;

    return classes;
});

const transactionDisplayDate = computed<string>(() => {
    if (mode.value !== TransactionEditPageMode.View || !showTimeInDefaultTimezone.value) {
        const dateTime = parseDateTimeFromUnixTimeWithTimezoneOffset(transaction.value.time, transaction.value.utcOffset);
        return formatDateTimeToLongDate(dateTime);
    }

    const dateTime = parseDateTimeFromUnixTimeWithTimezoneOffset(transaction.value.time, getTimezoneOffsetMinutes(transaction.value.time));
    return formatDateTimeToLongDate(dateTime);
});

const transactionDisplayTime = computed<string>(() => {
    if (mode.value !== TransactionEditPageMode.View || !showTimeInDefaultTimezone.value) {
        const dateTime = parseDateTimeFromUnixTimeWithTimezoneOffset(transaction.value.time, transaction.value.utcOffset);
        return formatDateTimeToLongTime(dateTime);
    }

    const dateTime = parseDateTimeFromUnixTimeWithTimezoneOffset(transaction.value.time, getTimezoneOffsetMinutes(transaction.value.time));
    const utcOffset = numeralSystem.value.replaceWesternArabicDigitsToLocalizedDigits(getTimezoneOffset(transaction.value.time));
    return `${formatDateTimeToLongTime(dateTime)} (UTC${utcOffset})`;
});

const transactionDisplayTimezoneName = computed<string>(() => {
    for (const timezone of allTimezones.value) {
        if (timezone.name === transaction.value.timeZone) {
            return timezone.displayName;
        }
    }

    return '';
});

const transactionPictures = computed<Record<string, string | undefined>[]>(() => {
    const thumbs: Record<string, string | undefined>[] = [];

    if (!transaction.value.pictures || !transaction.value.pictures.length) {
        return thumbs;
    }

    for (const picture of transaction.value.pictures) {
        thumbs.push({
            url: getTransactionPictureUrl(picture)
        });
    }

    return thumbs;
});

const transactionThumbs = computed<(string | undefined)[]>(() => {
    const thumbs: (string | undefined)[] = [];

    if (!transaction.value.pictures || !transaction.value.pictures.length) {
        return thumbs;
    }

    for (const picture of transaction.value.pictures) {
        thumbs.push(getTransactionPictureUrl(picture));
    }

    return thumbs;
});

const transactionDisplayScheduledFrequency = computed<string>(() => {
    if (pageTypeAndMode?.type !== TransactionEditPageType.Template) {
        return '';
    }

    const template = transaction.value as TransactionTemplate;

    if (template.scheduledFrequencyType === ScheduledTemplateFrequencyType.Disabled.type) {
        return tt('Disabled');
    }

    const items = (template.scheduledFrequency || '').split(',');
    const scheduledFrequencyValues: number[] = [];

    for (const item of items) {
        if (item) {
            scheduledFrequencyValues.push(parseInt(item));
        }
    }

    if (template.scheduledFrequencyType === ScheduledTemplateFrequencyType.Daily.type) {
        return tt('Daily');
    } else if (template.scheduledFrequencyType === ScheduledTemplateFrequencyType.EveryNDays.type) {
        if (scheduledFrequencyValues.length) {
            return tt('format.misc.everyNDays', {
                n: scheduledFrequencyValues[0]
            });
        } else {
            return tt('Every N Days');
        }
    } else if (template.scheduledFrequencyType === ScheduledTemplateFrequencyType.Weekly.type) {
        if (scheduledFrequencyValues.length) {
            return tt('format.misc.everyMultiDaysOfWeek', {
                days: getMultiWeekdayLongNames(scheduledFrequencyValues, firstDayOfWeek.value)
            });
        } else {
            return tt('Weekly');
        }
    } else if (template.scheduledFrequencyType === ScheduledTemplateFrequencyType.Monthly.type) {
        if (scheduledFrequencyValues.length) {
            return tt('format.misc.everyMultiDaysOfMonth', {
                days: getMultiMonthdayShortNames(scheduledFrequencyValues)
            });
        } else {
            return tt('Monthly');
        }
    } else if (template.scheduledFrequencyType === ScheduledTemplateFrequencyType.Yearly.type) {
        if (scheduledFrequencyValues.length) {
            return tt('format.misc.everyMultiDaysOfYear', {
                days: getMultiMonthAndDayLongNames(scheduledFrequencyValues)
            });
        } else {
            return tt('Yearly');
        }
    } else {
        return '';
    }
});

const transactionDisplayScheduledStartDate = computed<string>(() => {
    if (pageTypeAndMode?.type !== TransactionEditPageType.Template) {
        return '';
    }

    const template = transaction.value as TransactionTemplate;

    if (template.scheduledStartDate) {
        return formatGregorianTextualYearMonthDayToLongDate(template.scheduledStartDate);
    } else {
        return tt('No limit');
    }
});

const transactionDisplayScheduledEndDate = computed<string>(() => {
    if (pageTypeAndMode?.type !== TransactionEditPageType.Template) {
        return '';
    }

    const template = transaction.value as TransactionTemplate;

    if (template.scheduledEndDate) {
        return formatGregorianTextualYearMonthDayToLongDate(template.scheduledEndDate);
    } else {
        return tt('No limit');
    }
});

function getPageTypeNameMode(): { type: TransactionEditPageType, mode: TransactionEditPageMode } | null {
    if (props.f7route.path === '/transaction/add') {
        return {
            type: TransactionEditPageType.Transaction,
            mode: TransactionEditPageMode.Add
        };
    } else if (props.f7route.path === '/transaction/edit') {
        return {
            type: TransactionEditPageType.Transaction,
            mode: TransactionEditPageMode.Edit
        };
    } else if (props.f7route.path === '/transaction/detail') {
        return {
            type: TransactionEditPageType.Transaction,
            mode: TransactionEditPageMode.View
        };
    } else if (props.f7route.path === '/template/add') {
        return {
            type: TransactionEditPageType.Template,
            mode: TransactionEditPageMode.Add
        };
    } else if (props.f7route.path === '/template/edit') {
        return {
            type: TransactionEditPageType.Template,
            mode: TransactionEditPageMode.Edit
        };
    } else {
        return null;
    }
}

function getFontClassByAmount(amount: number): string {
    if (amount >= 10000000000 || amount <= -10000000000) {
        return 'ebk-extra-small-amount';
    } if (amount >= 100000000 || amount <= -100000000) {
        return 'ebk-small-amount';
    } else if (amount >= 1000000 || amount <= -1000000) {
        return 'ebk-normal-amount';
    } else {
        return 'ebk-large-amount';
    }
}

function getQueryTransactionOptions(): SetTransactionOptions {
    return {
        time: query['time'] ? parseInt(query['time']) : undefined,
        type: query['type'] ? parseInt(query['type']) : 0,
        categoryId: query['categoryId'],
        accountId: query['accountId'],
        destinationAccountId: query['destinationAccountId'],
        amount: query['amount'] ? parseInt(query['amount']) : undefined,
        destinationAmount: query['destinationAmount'] ? parseInt(query['destinationAmount']) : undefined,
        tagIds: query['tagIds'],
        comment: query['comment']
    };
}

function findCachedTransactionById(transactionId: string): Transaction | null {
    for (const monthList of transactionsStore.transactions) {
        for (const item of monthList.items) {
            if (item.id === transactionId) {
                return item;
            }
        }
    }

    return null;
}

function init(): void {
    if (!pageTypeAndMode) {
        showToast('Parameter Invalid');
        loadingError.value = 'Parameter Invalid';
        return;
    }

    loading.value = true;

    const initOptions = getQueryTransactionOptions();
    let preloadedFromCache = false;

    if (pageTypeAndMode.type === TransactionEditPageType.Transaction &&
        query['id'] &&
        (mode.value === TransactionEditPageMode.View || mode.value === TransactionEditPageMode.Edit) &&
        accountsStore.allAccounts.length > 0 &&
        Object.keys(transactionCategoriesStore.allTransactionCategoriesMap).length > 0 &&
        !transactionTagsStore.transactionTagGroupListStateInvalid &&
        !transactionTagsStore.transactionTagListStateInvalid) {
        const cachedTx = findCachedTransactionById(query['id']);

        if (cachedTx) {
            if (mode.value === TransactionEditPageMode.Edit) {
                editId.value = query['id'];
            }

            setTransactionModel(cachedTx, initOptions, true);
            loading.value = false;
            preloadedFromCache = true;
        }
    }

    const promises: Promise<unknown>[] = [
        accountsStore.loadAllAccounts({ force: false }),
        transactionCategoriesStore.loadAllCategories({ force: false }),
        Promise.all([
            transactionTagsStore.loadAllTagGroups({ force: false }),
            transactionTagsStore.loadAllTags({ force: false })
        ]),
        transactionTemplatesStore.loadAllNormalTemplates({ force: false })
    ];

    if (pageTypeAndMode.type === TransactionEditPageType.Transaction) {
        if (query['id']) {
            if (mode.value === TransactionEditPageMode.Edit) {
                editId.value = query['id'];
            } else if (mode.value === TransactionEditPageMode.Add) {
                duplicateFromId.value = query['id'];
            }

            promises.push(transactionsStore.getTransaction({ transactionId: query['id'], withPictures: mode.value !== TransactionEditPageMode.Add }));
        }
    } else if (pageTypeAndMode.type === TransactionEditPageType.Template) {
        const template = TransactionTemplate.createNewTransactionTemplate(transaction.value);
        template.name = '';

        if (query['templateType']) {
            template.templateType = parseInt(query['templateType']);
        }

        if (template.templateType === TemplateType.Schedule.type) {
            template.scheduledFrequencyType = ScheduledTemplateFrequencyType.Disabled.type;
            template.scheduledFrequency = '';
        }

        transaction.value = template;

        if (query['id']) {
            if (mode.value === TransactionEditPageMode.Edit) {
                editId.value = query['id'];
            }

            promises.push(transactionTemplatesStore.getTemplate({ templateId: query['id'] }));
        }
    }

    if (!preloadedFromCache) {
        if (initOptions.type &&
            initOptions.type >= TransactionType.Income &&
            initOptions.type <= TransactionType.Transfer) {
            transaction.value.type = initOptions.type;
        } else if (initOptions.type === TransactionType.ModifyBalance &&
            pageTypeAndMode.type === TransactionEditPageType.Transaction &&
            mode.value === TransactionEditPageMode.View) {
            transaction.value.type = initOptions.type;
        }
    }

    if (mode.value === TransactionEditPageMode.Add) {
        clientSessionId.value = generateRandomUUID();
    }

    Promise.all(promises).then(function (responses) {
        if (query['id'] && !responses[4]) {
            if (pageTypeAndMode.type === TransactionEditPageType.Transaction) {
                showToast('Unable to retrieve transaction');
                loadingError.value = 'Unable to retrieve transaction';
            } else if (pageTypeAndMode.type === TransactionEditPageType.Template) {
                showToast('Unable to retrieve template');
                loadingError.value = 'Unable to retrieve template';
            }

            return;
        }

        let fromTransaction: Transaction | TransactionTemplate | null = null;

        if (pageTypeAndMode.type === TransactionEditPageType.Transaction) {
            if (query['id'] && responses[4] instanceof Transaction) {
                fromTransaction = responses[4];
            } else if (query['templateId'] && transactionTemplatesStore.allNormalTransactionTemplatesMap) {
                fromTransaction = (transactionTemplatesStore.allNormalTransactionTemplatesMap as Record<string, TransactionTemplate>)[query['templateId']] ?? null;

                if (fromTransaction) {
                    addByTemplateId.value = fromTransaction.id;
                }
            } else if (query['noTransactionDraft'] !== 'true' && (settingsStore.appSettings.autoSaveTransactionDraft === 'enabled' || settingsStore.appSettings.autoSaveTransactionDraft === 'confirmation') && transactionsStore.transactionDraft) {
                fromTransaction = Transaction.ofDraft(transactionsStore.transactionDraft);
                hasRestoredDraft = !!fromTransaction;
            }
        } else if (pageTypeAndMode.type === TransactionEditPageType.Template && responses[4] instanceof TransactionTemplate) {
            if (query['id']) {
                fromTransaction = responses[4];
            }
        }

        if (preloadedFromCache && mode.value === TransactionEditPageMode.Edit) {
            if (fromTransaction instanceof Transaction && fromTransaction.pictures && fromTransaction.pictures.length > 0) {
                transaction.value.clearPictures();
                for (const pic of fromTransaction.pictures) {
                    transaction.value.addPicture(pic);
                }
            }
        } else {
            setTransactionModel(
                fromTransaction,
                initOptions,
                pageTypeAndMode.type === TransactionEditPageType.Transaction && (mode.value === TransactionEditPageMode.Edit || mode.value === TransactionEditPageMode.View)
            );
        }

        if (pageTypeAndMode.type === TransactionEditPageType.Transaction && query['id'] && responses[4] instanceof Transaction) {
            if (fromTransaction && query['withTime'] && query['withTime'] === 'true') {
                transaction.value.time = fromTransaction.time;
                transaction.value.timeZone = fromTransaction.timeZone;
                transaction.value.utcOffset = fromTransaction.utcOffset;
            }

            if (fromTransaction && query['withGeoLocation'] && query['withGeoLocation'] === 'true') {
                transaction.value.setGeoLocation(fromTransaction.geoLocation);
            }
        } else if (pageTypeAndMode.type === TransactionEditPageType.Template && query['id'] && responses[4] instanceof TransactionTemplate) {
            const template = responses[4];
            transaction.value.id = template.id;

            if (!(transaction.value instanceof TransactionTemplate)) {
                transaction.value = TransactionTemplate.createNewTransactionTemplate(transaction.value);
            }

            (transaction.value as TransactionTemplate).fillFrom(template);
        }

        if (props.autoUploadPicture) {
            showTransactionPictures.value = true;
            uploadPicture(props.autoUploadPicture);
        }

        initialTemplateFields = JSON.stringify(transaction.value.toTransactionDraft());
        loading.value = false;

        if (isDefined(props.autoRecognizeClipboardText)) {
            pastedText.value = props.autoRecognizeClipboardText;

            if (pastedText.value && !settingsStore.appSettings.alwaysRequireConfirmationOfClipboardContentBeforeSubmission) {
                recognizeText(pastedText.value);
            } else {
                showAITextRecognitionSheet.value = true;
            }
        }
    }).catch(error => {
        logger.error('failed to load essential data for editing transaction', error);

        if (error.processed) {
            loading.value = false;
        } else {
            loadingError.value = error;
            showToast(error.message || error);
        }
    });
}

function save(afterAction: AfterSaveAction): void {
    const router = props.f7router;

    if (mode.value === TransactionEditPageMode.View) {
        return;
    }

    const problemMessage = inputEmptyProblemMessage.value;

    if (problemMessage) {
        showAlert(problemMessage);
        return;
    }

    if (pageTypeAndMode?.type === TransactionEditPageType.Transaction && (mode.value === TransactionEditPageMode.Add || mode.value === TransactionEditPageMode.Edit)) {
        const doSubmit = function () {
            submitting.value = true;
            showLoading(() => submitting.value);

            transactionsStore.saveTransaction({
                transaction: transaction.value as Transaction,
                defaultCurrency: defaultCurrency.value,
                isEdit: mode.value === TransactionEditPageMode.Edit,
                clientSessionId: clientSessionId.value
            }).then(() => {
                submitting.value = false;
                submitted.value = true;
                hideLoading();

                if (mode.value === TransactionEditPageMode.Add && query['noTransactionDraft'] !== 'true' && !addByTemplateId.value && !duplicateFromId.value) {
                    transactionsStore.clearTransactionDraft();
                }

                if (mode.value === TransactionEditPageMode.Add && (afterAction === AfterSaveAction.StayWithNewTransaction || afterAction === AfterSaveAction.StayWithCurrentTransaction)) {
                    showToast('You have added a new transaction');
                    categoryTagHistory.clear();
                    updateTransactionModelByAfterSaveAction(afterAction, getQueryTransactionOptions());
                    if (afterAction === AfterSaveAction.StayWithNewTransaction) {
                        mozeCategoryTab.value = 'suggested';
                    }
                    initialTemplateFields = JSON.stringify(transaction.value.toTransactionDraft());
                    hasRestoredDraft = false;
                    clientSessionId.value = generateRandomUUID();
                } else {
                    if (mode.value === TransactionEditPageMode.Add) {
                        showToast('You have added a new transaction');
                    } else if (mode.value === TransactionEditPageMode.Edit) {
                        showToast('You have saved this transaction');
                    }

                    router.back();
                }
            }).catch(error => {
                submitting.value = false;
                hideLoading();

                if (error.error && (error.error.errorCode === KnownErrorCode.TransactionCannotCreateInThisTime || error.error.errorCode === KnownErrorCode.TransactionCannotModifyInThisTime)) {
                    showConfirm('You have set this time range to prevent editing transactions. Would you like to change the editable transaction range to All?', () => {
                        submitting.value = true;
                        showLoading(() => submitting.value);

                        userStore.updateUserTransactionEditScope({
                            transactionEditScope: TransactionEditScopeType.All.type
                        }).then(() => {
                            submitting.value = false;
                            hideLoading();

                            showToast('Your editable transaction range has been set to All');
                        }).catch(error => {
                            submitting.value = false;
                            hideLoading();

                            if (!error.processed) {
                                showToast(error.message || error);
                            }
                        });
                    });
                } else if (!error.processed) {
                    showToast(error.message || error);
                }
            });
        };

        if (transaction.value.sourceAmount === 0) {
            showConfirm('Are you sure you want to save this transaction with a zero amount?', () => {
                doSubmit();
            });
        } else {
            doSubmit();
        }
    } else if (pageTypeAndMode?.type === TransactionEditPageType.Template && (mode.value === TransactionEditPageMode.Add || mode.value === TransactionEditPageMode.Edit)) {
        submitting.value = true;
        showLoading(() => submitting.value);

        transactionTemplatesStore.saveTemplateContent({
            template: transaction.value as TransactionTemplate,
            isEdit: mode.value === TransactionEditPageMode.Edit,
            clientSessionId: clientSessionId.value
        }).then(() => {
            submitting.value = false;
            submitted.value = true;
            hideLoading();

            if (mode.value === TransactionEditPageMode.Add) {
                showToast('You have added a new template');
            } else if (mode.value === TransactionEditPageMode.Edit) {
                showToast('You have saved this template');
            }

            router.back();
        }).catch(error => {
            submitting.value = false;
            hideLoading();

            if (!error.processed) {
                showToast(error.message || error);
            }
        });
    }
}

function quickSave(): void {
    if (mode.value === TransactionEditPageMode.View) {
        return;
    }

    if (pageTypeAndMode?.type === TransactionEditPageType.Transaction && mode.value === TransactionEditPageMode.Add) {
        const quickAddActionType = settingsStore.appSettings.quickAddButtonActionInMobileTransactionEditPage;

        if (quickAddActionType === TransactionQuickAddButtonActionType.OpenMenu.type) {
            showQuickSavePopover.value = true;
            return;
        } else if (quickAddActionType === TransactionQuickAddButtonActionType.SaveAndAddNewTransaction.type) {
            save(AfterSaveAction.StayWithNewTransaction);
            return;
        } else if (quickAddActionType === TransactionQuickAddButtonActionType.SaveAndKeepCurrentData.type) {
            save(AfterSaveAction.StayWithCurrentTransaction);
            return;
        }
    }

    save(AfterSaveAction.GoBack);
}

function recognizeText(text: string): void {
    if (recognizing.value || loading.value || submitting.value) {
        return;
    }

    if (!text || !text.trim()) {
        return;
    }

    recognizing.value = true;
    showCancelableLoading('Recognizing', 'AI can make mistakes. Check important info.');

    transactionsStore.recognizeTransactionText({ text }).then(response => {
        updateTransactionModelFromRecognizedResponse(response);
        closeAllDialog();
        recognizing.value = false;
    }).catch(error => {
        closeAllDialog();
        recognizing.value = false;

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function recognizeFromClipboard(): void {
    if (recognizing.value || loading.value || submitting.value) {
        return;
    }

    pastedText.value = '';

    if (isSupportClipboard && !isiOS()) {
        navigator.clipboard.readText().then(text => {
            pastedText.value = text && text.trim() ? text.trim() : '';

            if (pastedText.value && !settingsStore.appSettings.alwaysRequireConfirmationOfClipboardContentBeforeSubmission) {
                recognizeText(pastedText.value);
            } else {
                showAITextRecognitionSheet.value = true;
            }
        }).catch(error => {
            logger.error('failed to read clipboard', error);
            showAITextRecognitionSheet.value = true;
        });
    } else {
        showAITextRecognitionSheet.value = true;
    }
}

function pasteAmount(type: 'sourceAmount' | 'destinationAmount'): void {
    if (mode.value === TransactionEditPageMode.View || !isSupportClipboard) {
        return;
    }

    navigator.clipboard.readText().then(text => {
        if (!text) {
            return;
        }

        const parsedAmount = parseAmountFromLocalizedNumerals(text);

        if (Number.isNaN(parsedAmount) || !Number.isFinite(parsedAmount)) {
            showToast('Cannot parse amount from clipboard');
            return;
        }

        if (parsedAmount < TRANSACTION_MIN_AMOUNT || parsedAmount > TRANSACTION_MAX_AMOUNT) {
            showToast('Numeric Overflow');
            return;
        }

        if (type === 'sourceAmount') {
            transaction.value.sourceAmount = parsedAmount;
        } else if (type === 'destinationAmount') {
            transaction.value.destinationAmount = parsedAmount;
        }
    }).catch(error => {
        logger.error('failed to read clipboard text', error);
        showToast('Unable to read clipboard text');
    });
}

function updateGeoLocation(forceUpdate: boolean): void {
    if (!isSupportGeoLocation) {
        logger.warn('this browser does not support geo location');

        if (forceUpdate) {
            showToast('Unable to retrieve current position');
        }
        return;
    }

    navigator.geolocation.getCurrentPosition(function (position) {
        if (!position || !position.coords) {
            logger.error('current position is null');
            geoLocationStatus.value = GeoLocationStatus.Error;

            if (forceUpdate) {
                showToast('Unable to retrieve current position');
            }

            return;
        }

        geoLocationStatus.value = GeoLocationStatus.Success;

        transaction.value.setLatitudeAndLongitude(position.coords.latitude, position.coords.longitude);
    }, function (err) {
        logger.error('cannot retrieve current position', err);
        geoLocationStatus.value = GeoLocationStatus.Error;

        if (forceUpdate) {
            showToast('Unable to retrieve current position');
        }
    });

    geoLocationStatus.value = GeoLocationStatus.Getting;
}

function clearGeoLocation(): void {
    geoLocationStatus.value = null;
    transaction.value.removeGeoLocation();
}

function showDateTimeDialog(sheetMode: string): void {
    if (mode.value === TransactionEditPageMode.View) {
        showTimeInDefaultTimezone.value = !showTimeInDefaultTimezone.value;
    } else {
        transactionDateTimeSheetMode.value = sheetMode;
        showTransactionDateTimeSheet.value = true;
    }
}

function showOpenPictureDialog(): void {
    if (!canAddTransactionPicture.value || submitting.value) {
        return;
    }

    pictureInput.value?.click();
}

function uploadPicture(file: File): void {
    if (!file) {
        return;
    }

    uploadingPicture.value = true;
    submitting.value = true;

    compressJpgImageByQuality(file, imageUploadQualityType.value).then(blob => {
        return transactionsStore.uploadTransactionPicture({
            pictureFile: KnownFileType.JPG.createFileFromBlob(blob, "image")
        });
    }).then(response => {
        transaction.value.addPicture(response);
        uploadingPicture.value = false;
        submitting.value = false;
    }).catch(error => {
        uploadingPicture.value = false;
        submitting.value = false;

        if (!error.processed) {
            showToast(error.message || error);
        }
    });
}

function viewOrRemovePicture(pictureInfo: TransactionPictureInfoBasicResponse): void {
    if (mode.value !== TransactionEditPageMode.Add && mode.value !== TransactionEditPageMode.Edit && transaction.value.pictures && transaction.value.pictures.length) {
        pictureBrowser.value?.open();
        return;
    }

    showConfirm('Are you sure you want to remove this transaction picture?', () => {
        removingPictureId.value = pictureInfo.pictureId;
        submitting.value = true;

        transactionsStore.removeUnusedTransactionPicture({ pictureInfo }).then(response => {
            if (response) {
                transaction.value.removePicture(pictureInfo);
            }

            removingPictureId.value = '';
            submitting.value = false;
        }).catch(error => {
            if (error.error && error.error.errorCode === KnownErrorCode.TransactionPictureNotFound) {
                transaction.value.removePicture(pictureInfo);
            } else if (!error.processed) {
                showToast(error.message || error);
            }

            removingPictureId.value = '';
            submitting.value = false;
        });
    });
}

function duplicate(withTime?: boolean, withGeoLocation?: boolean): void {
    props.f7router.navigate(`/transaction/add?id=${transaction.value.id}&type=${transaction.value.type}&withTime=${withTime ?? false}&withGeoLocation=${withGeoLocation ?? false}`);
}

function onUploadPicture(event: Event): void {
    if (!event || !event.target) {
        return;
    }

    const el = event.target as HTMLInputElement;

    if (!el.files || !el.files.length || !el.files[0]) {
        return;
    }

    const pictureFile = el.files[0] as File;

    el.value = '';
    uploadPicture(pictureFile);
}

function onPageAfterIn(): void {
    routeBackOnError(props.f7router, loadingError);

    if (!loading.value) {
        accountsStore.loadAllAccounts({ force: false });
        transactionCategoriesStore.loadAllCategories({ force: false });
    }

    if (settingsStore.appSettings.autoGetCurrentGeoLocation && mode.value === TransactionEditPageMode.Add
        && !geoLocationStatus.value && !transaction.value.geoLocation) {
        updateGeoLocation(false);
    }
}

function onPageBeforeOut(): void {
    if (submitted.value || pageTypeAndMode?.type !== TransactionEditPageType.Transaction || mode.value !== TransactionEditPageMode.Add || query['noTransactionDraft'] === 'true' || addByTemplateId.value || duplicateFromId.value) {
        return;
    }

    const initAmount: number | undefined = query['amount'] ? parseInt(query['amount']) : undefined;

    if (settingsStore.appSettings.autoSaveTransactionDraft === 'confirmation') {
        if (transactionsStore.isTransactionDraftModified(transaction.value, initAmount, query['categoryId'], query['accountId'], query['tagIds'], firstVisibleAccountId.value)) {
            showConfirm('Do you want to save this transaction draft?', () => {
                transactionsStore.saveTransactionDraft(transaction.value, initAmount, query['categoryId'], query['accountId'], query['tagIds'], firstVisibleAccountId.value);
            }, () => {
                transactionsStore.clearTransactionDraft();
            });
        } else {
            transactionsStore.clearTransactionDraft();
        }
    } else if (settingsStore.appSettings.autoSaveTransactionDraft === 'enabled') {
        transactionsStore.saveTransactionDraft(transaction.value, initAmount, query['categoryId'], query['accountId'], query['tagIds'], firstVisibleAccountId.value);
    }
}

init();
</script>

<style>
.category-separate-icon.icon {
    margin-inline-start: 5px;
    margin-inline-end: 5px;
    font-size: var(--ebk-category-separate-icon-font-size);
    line-height: 16px;
    color: var(--f7-color-gray-tint);
}

.transaction-edit-amount {
    line-height: 53px;
}

.transaction-edit-amount .item-title {
    font-weight: bolder;
}

.transaction-edit-amount .item-header {
    padding-top: calc(var(--f7-typography-padding) / 2);
}

.transaction-edit-datetime .item-title {
    width: 100%;
}

.transaction-edit-datetime .item-title > .item-header > .transaction-edit-datetime-header {
    display: block;
    width: 100%;
}

.transaction-edit-datetime .item-title > .transaction-edit-datetime-title {
    display: flex;
    width: 100%;
}

.transaction-edit-datetime .item-title > .transaction-edit-datetime-title > .transaction-edit-datetime-time {
    flex-grow: 1;
    overflow: hidden;
    text-overflow: ellipsis;
}

.transaction-edit-timezone-name {
    padding-inline-start: 4px;
}

.transaction-edit-tag {
    --f7-chip-bg-color: var(--ebk-transaction-tag-chip-bg-color);
    margin-inline-end: 4px;
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
}

.chip.transaction-edit-tag .chip-media+.chip-label {
    margin-inline-start: 0;
}

.chip.transaction-edit-tag .chip-media i.icon {
    font-size: calc(var(--f7-chip-media-size) - 12px);
    height: calc(var(--f7-chip-media-size) - 12px);
}

.transaction-pictures {
    height: var(--ebk-transaction-picture-size);
}

.transaction-pictures .transaction-picture-container {
    width: var(--ebk-transaction-picture-size);
    height: var(--ebk-transaction-picture-size);
}

.transaction-pictures .transaction-picture-container .transaction-picture {
    width: 100%;
    height: 100%;
}

.transaction-pictures .transaction-picture-container .transaction-picture .transaction-picture-control-backdrop {
    width: 100%;
    height: 100%;
    position: absolute;
    z-index: 10;
    background-color: rgba(0, 0, 0, 0.4);
    border-radius: 8px;
}

.transaction-pictures .transaction-picture-container .transaction-picture .picture-control-icon {
    z-index: 15;
    font-size: var(--ebk-transaction-picture-add-icon-size);
}

.transaction-pictures .transaction-picture-container .transaction-picture .picture-remove-icon {
    background-color: transparent;
    color: rgba(255, 255, 255, 0.8);
    font-size: var(--ebk-transaction-picture-remove-icon-size);
}

.transaction-pictures .transaction-picture-container .transaction-picture img {
    object-fit: cover;
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    border-radius: 8px;
}

.transaction-pictures .transaction-picture-add {
    width: calc(var(--ebk-transaction-picture-size) - 2px);
    height: calc(var(--ebk-transaction-picture-size) - 4px);
    border: 2px dashed #ccc;
    border-radius: 8px;
}

.quick-entry-page {
    --moze-bg: #f4f6fa;
    --moze-surface: #ffffff;
    --moze-surface-elevated: #eef2f7;
    --moze-border: rgba(20, 32, 51, 0.12);
    --moze-border-strong: rgba(var(--f7-theme-color-rgb), 0.55);
    --moze-text: #1c2430;
    --moze-text-muted: #7b8799;
    --moze-badge-bg: #e6ecf5;
    --moze-badge-text: #2a3a52;
    --moze-action-bg: rgba(var(--f7-theme-color-rgb), 0.14);
    --moze-action-text: var(--f7-theme-color);
}

.dark .quick-entry-page {
    --moze-bg: #18212f;
    --moze-surface: #1e293b;
    --moze-surface-elevated: #273549;
    --moze-border: rgba(255, 255, 255, 0.11);
    --moze-border-strong: rgba(130, 177, 255, 0.65);
    --moze-text: #f3f6fb;
    --moze-text-muted: #7c8da6;
    --moze-badge-bg: #2b3a52;
    --moze-badge-text: #e2eaf6;
    --moze-action-bg: #2f3f57;
    --moze-action-text: #d7e3f4;
}

.quick-entry-page > .page-content {
    display: flex;
    flex-direction: column;
    overflow: hidden;
    padding-bottom: 0;
    background-color: var(--moze-bg);
}

.quick-entry-page .moze-navbar .navbar-bg {
    background-color: var(--moze-bg);
}

.quick-entry-page .moze-navbar .navbar-bg::after {
    display: none;
}

.quick-entry-page .moze-nav-circle-btn {
    width: 34px !important;
    height: 34px !important;
    min-width: 34px !important;
    padding: 0 !important;
    border-radius: 50%;
    background-color: var(--moze-surface);
    border: 1px solid var(--moze-border);
    display: inline-flex !important;
    align-items: center;
    justify-content: center;
    color: var(--moze-text) !important;
}

.quick-entry-page .moze-nav-circle-btn .icon {
    font-size: 18px;
}

.quick-entry-page .moze-nav-confirm-btn {
    margin-left: 6px;
}

.moze-type-tabs {
    flex-shrink: 0;
    display: flex;
    align-items: stretch;
    justify-content: space-around;
    padding: 0 8px;
    border-bottom: 1px solid var(--moze-border);
    background-color: var(--moze-bg);
}

.moze-type-tab {
    position: relative;
    appearance: none;
    border: none;
    background: transparent;
    color: var(--moze-text-muted);
    font-size: 14.5px;
    font-weight: 500;
    padding: 9px 14px 10px;
    cursor: pointer;
    -webkit-tap-highlight-color: transparent;
    transition: color 0.15s ease;
}

.moze-type-tab.active {
    color: var(--moze-text);
    font-weight: 600;
}

.moze-type-tab.active::after {
    content: '';
    position: absolute;
    left: 10px;
    right: 10px;
    bottom: 0;
    height: 2.5px;
    border-radius: 2px;
    background-color: #4aa3df;
}

.quick-entry-container {
    display: flex;
    flex-direction: column;
    flex: 1 1 auto;
    min-height: 0;
}

.quick-entry-body {
    flex: 1 1 auto;
    min-height: 0;
    overflow-y: auto;
    -webkit-overflow-scrolling: touch;
    padding-bottom: 16px;
}

.quick-entry-template-button.button {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    min-height: 44px;
    width: calc(100% - 28px);
    margin-inline: 14px;
    color: var(--moze-text);
    background: var(--moze-surface-elevated);
    text-transform: none;
}

.quick-entry-template-button .icon {
    font-size: 15px;
}

.moze-form-sections {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 6px 14px 10px;
}

.moze-media-amount-row {
    display: flex;
    align-items: stretch;
    gap: 10px;
}

.moze-photo-card {
    position: relative;
    width: 96px;
    min-width: 96px;
    height: 96px;
    border-radius: 16px;
    border: 1px solid var(--moze-border);
    background-color: var(--moze-surface);
    display: flex;
    align-items: center;
    justify-content: center;
    overflow: hidden;
    cursor: pointer;
    flex-shrink: 0;
}

.moze-photo-icon {
    font-size: 28px;
    color: var(--moze-text-muted);
    opacity: 0.7;
}

.moze-photo-thumb {
    width: 100%;
    height: 100%;
}

.moze-photo-thumb img {
    width: 100%;
    height: 100%;
    object-fit: cover;
}

.moze-photo-badge {
    position: absolute;
    right: 6px;
    bottom: 6px;
    min-width: 20px;
    height: 20px;
    padding: 0 5px;
    border-radius: 999px;
    background-color: rgba(0, 0, 0, 0.65);
    color: #fff;
    font-size: 11px;
    font-weight: 600;
    display: inline-flex;
    align-items: center;
    justify-content: center;
}

.moze-amount-stack {
    flex: 1 1 auto;
    min-width: 0;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    gap: 8px;
}

.moze-pill-box {
    display: flex;
    align-items: center;
    gap: 8px;
    height: 44px;
    padding: 0 10px 0 12px;
    border-radius: 14px;
    border: 1px solid var(--moze-border);
    background-color: var(--moze-surface);
    box-sizing: border-box;
    cursor: pointer;
    transition: border-color 0.15s ease, background-color 0.15s ease;
}

.moze-pill-box.active {
    border-color: var(--moze-border-strong);
    box-shadow: 0 0 0 1px var(--moze-border-strong);
}

.moze-currency-badge {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 4px 10px;
    border-radius: 8px;
    background-color: var(--moze-badge-bg);
    color: var(--moze-badge-text);
    font-size: 12.5px;
    font-weight: 700;
    letter-spacing: 0.3px;
    flex-shrink: 0;
}

.moze-currency-badge-sm {
    padding: 2px 6px;
    font-size: 11px;
}

.moze-amount-right {
    flex: 1 1 auto;
    min-width: 0;
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    justify-content: center;
    text-align: right;
}

.moze-amount-formula {
    font-size: 11px;
    line-height: 1.1;
    color: var(--moze-text-muted);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 100%;
}

.moze-amount-display {
    font-size: 20px !important;
    font-weight: 700;
    line-height: 1.15;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 100%;
}

.dark .moze-amount-display {
    color: var(--moze-text);
}

.moze-circle-action-btn {
    appearance: none;
    border: none;
    width: 26px;
    height: 26px;
    border-radius: 50%;
    background-color: var(--moze-action-bg);
    color: var(--moze-action-text);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 0;
    flex-shrink: 0;
    cursor: pointer;
}

.moze-circle-action-btn .icon {
    font-size: 14px;
}

.moze-transfer-amount-row {
    display: flex;
    align-items: center;
    gap: 6px;
    height: 44px;
}

.moze-transfer-amount-pill {
    flex: 1 1 0;
    min-width: 0;
    padding: 0 8px;
    justify-content: space-between;
}

.moze-transfer-amount-val {
    flex: 1 1 auto;
    min-width: 0;
    text-align: right;
    font-size: 15px;
    font-weight: 700;
    color: var(--moze-text);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
}

.moze-transfer-arrow {
    font-size: 14px;
    color: var(--moze-text-muted);
    flex-shrink: 0;
}

.moze-subinfo-pill {
    justify-content: space-between;
}

.moze-subinfo-icon {
    font-size: 18px;
    color: var(--moze-text-muted);
    flex-shrink: 0;
}

.moze-subinfo-text {
    flex: 1 1 auto;
    min-width: 0;
    text-align: right;
    font-size: 14px;
    color: var(--moze-text-muted);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
}

.moze-two-col-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
}

.moze-grid-pill {
    appearance: none;
    height: 46px;
    padding: 0 12px;
    border-radius: 14px;
    border: 1px solid var(--moze-border);
    background-color: var(--moze-surface);
    color: var(--moze-text);
    font-size: 15px;
    font-weight: 500;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    min-width: 0;
    transition: background-color 0.12s ease, transform 0.12s ease;
    -webkit-tap-highlight-color: transparent;
}

.moze-grid-pill:active {
    transform: scale(0.98);
    background-color: var(--moze-surface-elevated);
}

.moze-grid-pill.is-placeholder {
    color: var(--moze-text-muted);
    font-weight: 400;
}

.moze-grid-pill-full {
    grid-column: 1 / -1;
}

.moze-grid-pill-sm {
    height: 38px;
    font-size: 13px;
}

.moze-grid-pill-text {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 100%;
}

.moze-pictures-strip {
    display: flex;
    align-items: center;
    gap: 8px;
    overflow-x: auto;
    padding: 2px 0;
}

.moze-picture-chip {
    width: 48px;
    height: 48px;
    border-radius: 10px;
    overflow: hidden;
    border: 1px solid var(--moze-border);
    flex-shrink: 0;
    cursor: pointer;
}

.moze-picture-chip-img,
.moze-picture-chip-img img {
    width: 100%;
    height: 100%;
    object-fit: cover;
}

.moze-picture-add-chip {
    appearance: none;
    width: 48px;
    height: 48px;
    border-radius: 10px;
    border: 1px dashed var(--moze-border);
    background-color: var(--moze-surface);
    color: var(--moze-text-muted);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    cursor: pointer;
}

.moze-tags-row {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 6px;
    padding: 4px 2px;
    cursor: pointer;
}

.moze-tags-placeholder {
    font-size: 14px;
    color: var(--moze-text-muted);
}

.moze-tag-chip {
    display: inline-flex;
    align-items: center;
    padding: 3px 10px;
    border-radius: 999px;
    background-color: var(--moze-badge-bg);
    color: var(--moze-badge-text);
    font-size: 12.5px;
    font-weight: 500;
}

.moze-extra-toggle-btn {
    appearance: none;
    width: auto;
    border: none;
    background: transparent;
    color: var(--moze-text-muted);
    margin-left: auto;
    padding: 2px 6px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    cursor: pointer;
}

.moze-extra-toggle-btn .icon {
    font-size: 16px;
}

.moze-comment-box {
    position: relative;
    border-radius: 16px;
    border: 1px solid var(--moze-border);
    background-color: var(--moze-surface);
    padding: 12px 14px;
    transition: border-color 0.15s ease;
}

.moze-comment-box.focused {
    border-color: var(--moze-border-strong);
}

.moze-comment-textarea {
    width: 100%;
    min-height: 92px;
    border: none;
    outline: none;
    resize: none;
    background: transparent;
    color: var(--moze-text);
    font-size: 15px;
    line-height: 1.45;
    font-family: inherit;
    padding: 0;
    box-sizing: border-box;
}

.moze-comment-textarea::placeholder {
    color: var(--moze-text-muted);
}

.moze-comment-done-btn {
    appearance: none;
    width: auto;
    position: absolute;
    right: 10px;
    bottom: 10px;
    border: none;
    border-radius: 999px;
    padding: 4px 12px;
    background-color: var(--f7-theme-color);
    color: #fff;
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
}

.moze-numpad-dock {
    flex-shrink: 0;
    background-color: var(--moze-surface);
    border-top: 1px solid var(--moze-border);
}

.moze-numpad-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 6px 12px 2px;
}

.moze-numpad-quick-dates {
    display: flex;
    align-items: center;
    gap: 6px;
}

.moze-numpad-hide-btn {
    appearance: none;
    width: auto;
    border: none;
    background: transparent;
    color: var(--moze-text-muted);
    padding: 2px 6px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    cursor: pointer;
}

.moze-numpad-hide-btn .icon {
    font-size: 20px;
}

.quick-entry-date-pill {
    appearance: none;
    width: auto;
    border: 1px solid var(--moze-border);
    background-color: var(--moze-surface-elevated);
    color: var(--moze-text);
    border-radius: 999px;
    padding: 3px 10px;
    font-size: 12px;
    font-weight: 500;
    line-height: 1.3;
    white-space: nowrap;
    cursor: pointer;
}

.quick-entry-date-pill.active {
    background-color: var(--f7-theme-color);
    color: #fff;
    border-color: var(--f7-theme-color);
}
</style>
