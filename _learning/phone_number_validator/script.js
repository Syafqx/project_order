// const regex_validate_phoneNum = /^(?:\+?60|0)?(?:1[15]\d{8}|1[02346789]\d{7}|3\d{8}|[4-79]\d{7}|8[2-9]\d{7,8})$/
const regex_validate_phoneNum = /^(?:\+?60|0)?1(?:[15]\d{8}|[02346789]\d{7})$/
const regex_strip_phoneNum    = /[\s\-\(\)]/g

const phoneNum_raw_input = document.getElementById("phoneNum")
let phoneNum_raw_text;
let phoneNum_cleaned;
let phoneNum_validated;

function getValue() {
    phoneNum_raw_text  = phoneNum_raw_input.value
    phoneNum_cleaned = phoneNum_raw_text.replace(regex_strip_phoneNum, '');

    console.log("Cleaned:   "+phoneNum_cleaned)

    phoneNum_validated = phoneNum_cleaned.match(regex_validate_phoneNum)
    if(phoneNum_validated === null) {
        console.error("phone number is invalid!")
        alert("phone number is invalid!")
        return
    }
    console.log("Validated: "+phoneNum_validated)
    alert("Validated: "+phoneNum_validated)
}