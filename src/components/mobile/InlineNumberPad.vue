<template>
    <div class="inline-numpad">
        <div class="inline-numpad-grid">
            <div class="inline-numpad-keys">
                <f7-button class="inline-numpad-btn inline-numpad-btn-num" @pointerup="inputNum(7)">
                    <span class="inline-numpad-btn-text">{{ digits[7] }}</span>
                </f7-button>
                <f7-button class="inline-numpad-btn inline-numpad-btn-num" @pointerup="inputNum(8)">
                    <span class="inline-numpad-btn-text">{{ digits[8] }}</span>
                </f7-button>
                <f7-button class="inline-numpad-btn inline-numpad-btn-num" @pointerup="inputNum(9)">
                    <span class="inline-numpad-btn-text">{{ digits[9] }}</span>
                </f7-button>
                <f7-button class="inline-numpad-btn inline-numpad-btn-op" :class="{ 'inline-numpad-btn-op-active': currentSymbol === '÷' }" @pointerup="setSymbol('÷')">
                    <span class="inline-numpad-btn-text">&divide;</span>
                </f7-button>

                <f7-button class="inline-numpad-btn inline-numpad-btn-num" @pointerup="inputNum(4)">
                    <span class="inline-numpad-btn-text">{{ digits[4] }}</span>
                </f7-button>
                <f7-button class="inline-numpad-btn inline-numpad-btn-num" @pointerup="inputNum(5)">
                    <span class="inline-numpad-btn-text">{{ digits[5] }}</span>
                </f7-button>
                <f7-button class="inline-numpad-btn inline-numpad-btn-num" @pointerup="inputNum(6)">
                    <span class="inline-numpad-btn-text">{{ digits[6] }}</span>
                </f7-button>
                <f7-button class="inline-numpad-btn inline-numpad-btn-op" :class="{ 'inline-numpad-btn-op-active': currentSymbol === '×' }" @pointerup="setSymbol('×')">
                    <span class="inline-numpad-btn-text">&times;</span>
                </f7-button>

                <f7-button class="inline-numpad-btn inline-numpad-btn-num" @pointerup="inputNum(1)">
                    <span class="inline-numpad-btn-text">{{ digits[1] }}</span>
                </f7-button>
                <f7-button class="inline-numpad-btn inline-numpad-btn-num" @pointerup="inputNum(2)">
                    <span class="inline-numpad-btn-text">{{ digits[2] }}</span>
                </f7-button>
                <f7-button class="inline-numpad-btn inline-numpad-btn-num" @pointerup="inputNum(3)">
                    <span class="inline-numpad-btn-text">{{ digits[3] }}</span>
                </f7-button>
                <f7-button class="inline-numpad-btn inline-numpad-btn-op" :class="{ 'inline-numpad-btn-op-active': currentSymbol === '−' }" @pointerup="setSymbol('−')">
                    <span class="inline-numpad-btn-text">&minus;</span>
                </f7-button>

                <f7-button class="inline-numpad-btn inline-numpad-btn-num" @pointerup="inputDecimalSeparator()" v-if="supportDecimalSeparator">
                    <span class="inline-numpad-btn-text">{{ decimalSeparator }}</span>
                </f7-button>
                <f7-button class="inline-numpad-btn inline-numpad-btn-num" @pointerup="inputDoubleNum(0)" v-if="!supportDecimalSeparator">
                    <span class="inline-numpad-btn-text">{{ `${digits[0]}${digits[0]}` }}</span>
                </f7-button>
                <f7-button class="inline-numpad-btn inline-numpad-btn-num" @pointerup="inputNum(0)">
                    <span class="inline-numpad-btn-text">{{ digits[0] }}</span>
                </f7-button>
                <f7-button class="inline-numpad-btn inline-numpad-btn-num" :aria-label="tt('Delete')" @pointerup="backspace" @taphold="clear()">
                    <span class="inline-numpad-btn-text">
                        <f7-icon class="icon-with-direction" f7="delete_left"></f7-icon>
                    </span>
                </f7-button>
                <f7-button class="inline-numpad-btn inline-numpad-btn-op" :class="{ 'inline-numpad-btn-op-active': currentSymbol === '+' }" @pointerup="setSymbol('+')">
                    <span class="inline-numpad-btn-text">&plus;</span>
                </f7-button>
            </div>

            <div class="inline-numpad-actions">
                <f7-button class="inline-numpad-btn inline-numpad-btn-secondary"
                           :class="{ 'disabled': disabled }"
                           v-if="showSaveAndContinue"
                           @click="onSaveAndContinueClick">
                    <f7-icon f7="plus_circle" class="inline-numpad-action-icon"></f7-icon>
                    <span class="inline-numpad-action-label">{{ continueLabel || tt('Save and Add New') }}</span>
                </f7-button>
                <f7-button class="inline-numpad-btn inline-numpad-btn-secondary"
                           v-else
                           @pointerup="clear()">
                    <span class="inline-numpad-btn-text">C</span>
                </f7-button>

                <f7-button class="inline-numpad-btn inline-numpad-btn-primary"
                           :class="{ 'disabled': !currentSymbol && disabled }"
                           fill
                           @click="onConfirmClick">
                    <span class="inline-numpad-primary-text" v-if="currentSymbol">=</span>
                    <template v-else>
                        <f7-icon f7="checkmark_alt" class="inline-numpad-primary-icon"></f7-icon>
                        <span class="inline-numpad-primary-label">{{ confirmLabel || tt('OK') }}</span>
                    </template>
                </f7-button>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue';

import { useI18n } from '@/locales/helpers.ts';
import { useI18nUIComponents } from '@/lib/ui/mobile.ts';

import { type BigDecimal, NumeralSystem } from '@/core/numeral.ts';
import { AMOUNT_FACTOR } from '@/consts/numeral.ts';
import { ALL_CURRENCIES } from '@/consts/currency.ts';
import { isNumber } from '@/lib/common.ts';
import { BIG_DECIMAL_ZERO, parseBigDecimal, isBigDecimal } from '@/lib/numeral.ts';

const props = defineProps<{
    modelValue: number;
    minValue?: number;
    maxValue?: number;
    currency?: string;
    disabled?: boolean;
    showSaveAndContinue?: boolean;
    confirmLabel?: string;
    continueLabel?: string;
}>();

const emit = defineEmits<{
    (e: 'update:modelValue', value: number): void;
    (e: 'update:expression', value: string): void;
    (e: 'confirm'): void;
    (e: 'confirm:continue'): void;
}>();

const {
    tt,
    getAllLocalizedDigits,
    getCurrentNumeralSystemType,
    getCurrentDecimalSeparator,
    parseAmountFromWesternArabicNumerals,
    formatAmountToWesternArabicNumeralsWithoutDigitGrouping,
    appendDigitGroupingSymbolAndDecimalSeparator
} = useI18n();
const { showToast } = useI18nUIComponents();

const previousValue = ref<string>('');
const currentSymbol = ref<string>('');
const currentValue = ref<string>(getInitedStringValue(props.modelValue));
let lastEmittedValue: number | null = props.modelValue;

const numeralSystem = computed<NumeralSystem>(() => getCurrentNumeralSystemType());
const digits = computed<string[]>(() => getAllLocalizedDigits());
const decimalSeparator = computed<string>(() => getCurrentDecimalSeparator());

const supportDecimalSeparator = computed<boolean>(() => {
    if (!props.currency || !ALL_CURRENCIES[props.currency] || !isNumber(ALL_CURRENCIES[props.currency]!.fraction)) {
        return true;
    }

    return (ALL_CURRENCIES[props.currency]!.fraction as number) > 0;
});

const expressionDisplay = computed<string>(() => {
    if (!currentSymbol.value) {
        return '';
    }

    const finalPreviousValue = appendDigitGroupingSymbolAndDecimalSeparator(numeralSystem.value.replaceWesternArabicDigitsToLocalizedDigits(previousValue.value));
    let finalCurrentValue = currentValue.value;
    let currentValueSuffix = '';

    if (finalCurrentValue && finalCurrentValue[finalCurrentValue.length - 1] === decimalSeparator.value) {
        finalCurrentValue = finalCurrentValue.substring(0, finalCurrentValue.length - 1);
        currentValueSuffix = decimalSeparator.value;
    }

    finalCurrentValue = appendDigitGroupingSymbolAndDecimalSeparator(numeralSystem.value.replaceWesternArabicDigitsToLocalizedDigits(finalCurrentValue));

    if (currentValueSuffix) {
        finalCurrentValue += currentValueSuffix;
    }

    return `${finalPreviousValue} ${currentSymbol.value} ${finalCurrentValue}`.trim();
});

watch(expressionDisplay, (newVal) => {
    emit('update:expression', newVal);
});

watch(() => props.modelValue, (newValue) => {
    if (newValue === lastEmittedValue) {
        return;
    }

    syncFromValue(newValue);
});

function getInitedStringValue(value: number): string {
    return getStringValue(parseBigDecimal(value), true);
}

function getStringValue(value: BigDecimal, hideZero: boolean): string {
    if (!isBigDecimal(value)) {
        return '';
    }

    const textualNumber = formatAmountToWesternArabicNumeralsWithoutDigitGrouping(value, props.currency);
    const sep = getCurrentDecimalSeparator();
    const decimalSeparatorPos = textualNumber.indexOf(sep);

    if (decimalSeparatorPos < 0) {
        if (hideZero && textualNumber === NumeralSystem.WesternArabicNumerals.digitZero) {
            return '';
        }

        return textualNumber;
    }

    const integer = textualNumber.substring(0, decimalSeparatorPos);
    const decimals = textualNumber.substring(decimalSeparatorPos + 1, textualNumber.length);
    let newDecimals = '';

    for (let i = decimals.length - 1; i >= 0; i--) {
        if (decimals[i] !== NumeralSystem.WesternArabicNumerals.digitZero || newDecimals.length > 0) {
            newDecimals = decimals[i] + newDecimals;
        }
    }

    if (newDecimals.length < 1) {
        if (hideZero && integer === NumeralSystem.WesternArabicNumerals.digitZero) {
            return '';
        }

        return integer;
    }

    return `${integer}${sep}${newDecimals}`;
}

function emitCurrentNumericValue(): void {
    const raw = currentValue.value || (currentSymbol.value ? previousValue.value : '');
    const numericValue = raw ? parseAmountFromWesternArabicNumerals(raw) : 0;

    if (Number.isNaN(numericValue) || !Number.isFinite(numericValue)) {
        return;
    }

    lastEmittedValue = numericValue;
    emit('update:modelValue', numericValue);
}

function syncFromValue(value: number): void {
    previousValue.value = '';
    currentSymbol.value = '';
    currentValue.value = getInitedStringValue(value);
    lastEmittedValue = value;
}

function inputNum(num: number): void {
    if (!previousValue.value && currentSymbol.value === '−') {
        if (isNumber(props.minValue) && props.minValue >= 0) {
            return;
        }

        currentValue.value = '-' + currentValue.value;
        currentSymbol.value = '';
    }

    if (currentValue.value === NumeralSystem.WesternArabicNumerals.digitZero) {
        currentValue.value = num.toString();
        emitCurrentNumericValue();
        return;
    } else if (currentValue.value === `-${NumeralSystem.WesternArabicNumerals.digitZero}`) {
        currentValue.value = '-' + num.toString();
        emitCurrentNumericValue();
        return;
    }

    const decimalSeparatorPos = currentValue.value.indexOf(decimalSeparator.value);

    if (decimalSeparatorPos >= 0 && currentValue.value.substring(decimalSeparatorPos + 1, currentValue.value.length).length >= 2) {
        return;
    }

    const newValue = currentValue.value + num.toString();

    if (isNumber(props.minValue)) {
        const current = parseAmountFromWesternArabicNumerals(newValue);

        if (current < props.minValue) {
            return;
        }
    }

    if (isNumber(props.maxValue)) {
        const current = parseAmountFromWesternArabicNumerals(newValue);

        if (current > props.maxValue) {
            return;
        }
    }

    currentValue.value = newValue;
    emitCurrentNumericValue();
}

function inputDoubleNum(num: number): void {
    inputNum(num);
    inputNum(num);
}

function inputDecimalSeparator(): void {
    if (currentValue.value.indexOf(decimalSeparator.value) >= 0) {
        return;
    }

    if (!previousValue.value && currentSymbol.value === '−') {
        currentValue.value = '-' + currentValue.value;
        currentSymbol.value = '';
    }

    if (currentValue.value.length < 1) {
        currentValue.value = NumeralSystem.WesternArabicNumerals.digitZero;
    } else if (currentValue.value === '-') {
        currentValue.value = '-' + NumeralSystem.WesternArabicNumerals.digitZero;
    }

    currentValue.value = currentValue.value + decimalSeparator.value;
    emitCurrentNumericValue();
}

function setSymbol(symbol: string): void {
    if (currentValue.value) {
        if (currentSymbol.value) {
            const evaluated = evaluateExpression();

            if (!evaluated) {
                return;
            }
        }

        previousValue.value = currentValue.value;
        currentValue.value = '';
    } else if (!previousValue.value && symbol !== '−') {
        return;
    }

    currentSymbol.value = symbol;
}

function backspace(): void {
    if (!currentValue.value || currentValue.value.length < 1) {
        if (currentSymbol.value) {
            currentValue.value = previousValue.value;
            previousValue.value = '';
            currentSymbol.value = '';
            emitCurrentNumericValue();
        }

        return;
    }

    currentValue.value = currentValue.value.substring(0, currentValue.value.length - 1);
    emitCurrentNumericValue();
}

function clear(): void {
    currentValue.value = '';
    previousValue.value = '';
    currentSymbol.value = '';
    emitCurrentNumericValue();
}

function evaluateExpression(): boolean {
    if (currentSymbol.value && currentValue.value.length >= 1) {
        const previous: BigDecimal = parseBigDecimal(parseAmountFromWesternArabicNumerals(previousValue.value));
        const current: BigDecimal = parseBigDecimal(parseAmountFromWesternArabicNumerals(currentValue.value));
        let finalValue: BigDecimal = BIG_DECIMAL_ZERO;

        switch (currentSymbol.value) {
            case '+':
                finalValue = previous.add(current);
                break;
            case '−':
                finalValue = previous.subtract(current);
                break;
            case '×':
                finalValue = previous.multiply(current).divide(AMOUNT_FACTOR).truncate();
                break;
            case '÷':
                if (current.isZero()) {
                    showToast('Numeric Overflow');
                    return false;
                }
                finalValue = previous.multiply(AMOUNT_FACTOR).divide(current).truncate();
                break;
            default:
                finalValue = previous;
        }

        if (isNumber(props.minValue) && finalValue.lessThan(props.minValue)) {
            showToast('Numeric Overflow');
            return false;
        }

        if (isNumber(props.maxValue) && finalValue.greaterThan(props.maxValue)) {
            showToast('Numeric Overflow');
            return false;
        }

        currentValue.value = getStringValue(finalValue, false);
        previousValue.value = '';
        currentSymbol.value = '';
        emitCurrentNumericValue();

        return true;
    } else if (currentSymbol.value && currentValue.value.length < 1) {
        currentValue.value = previousValue.value;
        previousValue.value = '';
        currentSymbol.value = '';
        emitCurrentNumericValue();

        return true;
    }

    return true;
}

function onConfirmClick(): void {
    if (currentSymbol.value) {
        evaluateExpression();
        return;
    }

    if (props.disabled) {
        return;
    }

    emit('confirm');
}

function onSaveAndContinueClick(): void {
    if (currentSymbol.value) {
        if (!evaluateExpression()) {
            return;
        }
    }

    if (props.disabled) {
        return;
    }

    emit('confirm:continue');
}

defineExpose({
    syncFromValue,
    evaluateExpression,
    clear
});
</script>

<style>
.inline-numpad {
    background-color: var(--f7-bars-bg-color, var(--f7-list-bg-color));
    border-top: 1px solid var(--f7-list-item-border-color, rgba(0, 0, 0, 0.1));
    padding-bottom: var(--f7-safe-area-bottom);
    flex-shrink: 0;
    user-select: none;
}

.inline-numpad-grid {
    display: flex;
    width: 100%;
}

.inline-numpad-keys {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    flex: 1 1 78%;
}

.inline-numpad-actions {
    display: flex;
    flex-direction: column;
    flex: 0 0 22%;
    min-width: 74px;
}

.inline-numpad-btn {
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    height: 54px;
    border-radius: 0;
    border-right: 1px solid var(--f7-page-bg-color);
    border-bottom: 1px solid var(--f7-page-bg-color);
    box-sizing: border-box;
    touch-action: manipulation;
    margin: 0;
    padding: 0 4px;
}

.inline-numpad-btn-num {
    background-color: var(--f7-list-bg-color);
}

.inline-numpad-btn-op {
    background-color: rgba(var(--f7-theme-color-rgb), 0.06);
}

.inline-numpad-btn-op-active {
    background-color: rgba(var(--f7-theme-color-rgb), 0.2);
}

.inline-numpad-btn-num:active,
.inline-numpad-btn-op:active,
.inline-numpad-btn-secondary:active {
    background-color: rgba(var(--f7-theme-color-rgb), 0.16);
}

.inline-numpad-btn-text {
    font-size: var(--ebk-numpad-normal-button-font-size, 22px);
    font-weight: 500;
    line-height: 1;
    color: var(--f7-text-color);
}

.inline-numpad-btn-secondary {
    flex: 1 1 50%;
    height: 108px;
    border-right: 0;
    background-color: rgba(var(--f7-theme-color-rgb), 0.1);
    color: var(--f7-theme-color);
}

.inline-numpad-btn-primary {
    flex: 1 1 50%;
    height: 108px;
    border-right: 0;
    border-bottom: 0;
}

.inline-numpad-action-icon {
    font-size: 20px;
    margin-bottom: 3px;
}

.inline-numpad-action-label {
    font-size: 11px;
    line-height: 1.15;
    font-weight: 500;
    white-space: normal;
    text-align: center;
}

.inline-numpad-primary-icon {
    font-size: 24px;
    margin-bottom: 2px;
}

.inline-numpad-primary-label {
    font-size: 13px;
    font-weight: 600;
    line-height: 1.1;
}

.inline-numpad-primary-text {
    font-size: 28px;
    font-weight: 600;
    line-height: 1;
}
</style>
