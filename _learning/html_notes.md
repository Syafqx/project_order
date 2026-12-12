# My DOM API handbook

DOM APIs generally has this 4 common operation:
1. Find, or *grab* the element in the DOM. This is the *backbone* of vanilla JS. You'll find it everywhere.
1. Change it; modify the content of the element that you've *grabbed*. Like adding attribute, and etc.
1. Read the content of the element.
1. React; make the element react to an events. You can ***Google*** all types of events.
### 1. FIND a node
This is where you define a const variable. There's couple of *flavor* you can choose from:
```js
const el = document.getElementById("myID")
```
```js
const el = document.getElementsByClassName("my-class-name")
```
```js
const el = document.getElementsByName("username")
// Just Google which element has Name attribute
```
```js
const el = document.getElementsByTagName("h1")
// Grab the element by the element name, like h1, div, span...
```
```js
const el = document.querySelector("#result")
// Google more info about it.
```

### 2. CHANGE it
With that `el`, you can modify the element:
```js
el.textContent = "Hello"     // set text (safe)
el.classList.add("error")    // toggle styling
```

### 3. READ from it
Self explainatory, read stuff from the selected element:
```js
const val = input.value
// .value is only for text input
// Use something like .textContent, .innerHTML, .innerText
// Google and read MDN to get further info..
```

### 4. REACT to something
This is for interactive element, such as button, and other stuff:
```js
btn.addEventListener("click", () => { ... })
// "click" is called event. You can Google what events is available.
// There's mouse events, keyboard events, form events, touch events, window and document events
```
`.addEventListerner(<events>, <function>)` is a common sight in Vanilla JS.

As usual, you can ***Google*** which elements got such interactivity.