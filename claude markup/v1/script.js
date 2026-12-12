/* Alpine reads this object: every property is state, every function is something the HTML can call. */
const WHATSAPP = '60000000000'; // replace with your number (country code, no +)

const app = () => ({
  // ---- state ----
  view:'menu', sheet:false, toast:'', bump:false, flash:{}, errors:{},
  tabs:[{id:'menu',icon:'🍞',label:'Menu'},{id:'track',icon:'📍',label:'Track order'},{id:'contact',icon:'💬',label:'Contact'}],
  steps:['Order received','Ready for pickup','Picked up'],
  items:[ // later this list comes from your Go backend as JSON
    {id:1,name:'Milk buns',desc:'Soft, pillowy, baked this morning.',price:6,stock:12,emoji:'🍞',bg:'#f6d98b'},
    {id:2,name:'Egg mayo sandwich',desc:'Thick-cut bread, soft-boiled eggs.',price:7,stock:8,emoji:'🥪',bg:'#bfe0c8'},
    {id:3,name:'Homemade ice cream',desc:'Small tub. Flavour changes with the week.',price:5,stock:15,emoji:'🍦',bg:'#f2c1b8'},
    {id:4,name:'Pandan chiffon cake',desc:'Whole cake, light and fragrant.',price:18,stock:3,emoji:'🍰',bg:'#a9d9b8'}
  ],
  cart:{}, orders:[], last:null, f:{name:'',phone:''}, trk:{no:'',pin:''}, found:null, searched:false,

  // ---- startup: restore cart, then simulate other customers ----
  init(){
    try{const s=JSON.parse(localStorage.getItem('hk-demo')||'{}');this.cart=s.cart||{};this.orders=s.orders||[]}catch(e){}
    this.$watch('cart',()=>this.save()); this.$watch('orders',()=>this.save());
    setInterval(()=>this.fakeSale(),9000); // DEMO ONLY: stands in for the live stock stream from the server
  },
  save(){try{localStorage.setItem('hk-demo',JSON.stringify({cart:this.cart,orders:this.orders}))}catch(e){}},

  // ---- cart ----
  q(id){return this.cart[id]||0},
  add(i){
    if(this.q(i.id)>=i.stock) return this.say('That is all we have of '+i.name);
    this.cart[i.id]=this.q(i.id)+1; this.bump=true; setTimeout(()=>this.bump=false,300);
  },
  sub(i){const n=this.q(i.id)-1; n>0 ? this.cart[i.id]=n : delete this.cart[i.id]},
  get count(){return Object.values(this.cart).reduce((a,b)=>a+b,0)},
  get lines(){return this.items.filter(i=>this.q(i.id)>0)},
  get total(){return this.lines.reduce((s,i)=>s+i.price*this.q(i.id),0)},
  money(n){return 'RM '+n.toFixed(2)},
  say(m){this.toast=m; clearTimeout(this._t); this._t=setTimeout(()=>this.toast='',2600)},

  // ---- pretend someone else just ordered ----
  fakeSale(){
    const open=this.items.filter(i=>i.stock>0); if(!open.length) return;
    const i=open[Math.floor(Math.random()*open.length)];
    i.stock--; this.flash[i.id]=true; setTimeout(()=>this.flash[i.id]=false,900);
    if(this.q(i.id)>i.stock){ // someone grabbed what was in your cart
      i.stock ? this.cart[i.id]=i.stock : delete this.cart[i.id];
      this.say(i.name+': only '+i.stock+' left, cart updated');
    }
  },

  // ---- checkout ----
  place(){
    this.errors={};
    if(!this.f.name.trim()) this.errors.name='Enter your name';
    if(!/^\+?[0-9 \-]{8,15}$/.test(this.f.phone.trim())) this.errors.phone='Enter a phone number, for example 012-345 6789';
    if(Object.keys(this.errors).length) return;
    const o={no:101+this.orders.length,name:this.f.name.trim(),phone:this.f.phone.replace(/\D/g,''),
      lines:this.lines.map(i=>this.q(i.id)+'× '+i.name),total:this.total,status:0};
    this.lines.forEach(i=>i.stock-=this.q(i.id)); // the real server must do this check itself, atomically
    this.orders.push(o); this.last=o; this.cart={}; this.sheet=false; this.view='done'; window.scrollTo(0,0);
  },
  waLink(o){return 'https://wa.me/'+WHATSAPP+'?text='+encodeURIComponent('Hi! My order number is #'+o.no+' ('+o.name+').')},

  // ---- track ----
  find(){
    const pin=this.trk.pin.trim();
    this.found=this.orders.find(o=>String(o.no)===this.trk.no.trim() && pin.length===4 && o.phone.endsWith(pin))||null;
    this.searched=true;
  },
  advance(){if(this.found&&this.found.status<2) this.found.status++} // DEMO ONLY: you will do this from the CLI
});