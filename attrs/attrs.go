package attrs

const (
	// Universal Attributes
	Accesskey       = "accesskey"
	Alt             = "alt"
	Class           = "class"
	Contenteditable = "contenteditable"
	Dir             = "dir" // Direction, e.g., "ltr" or "rtl"
	Enterkeyhint    = "enterkeyhint"
	Hidden          = "hidden" // Accepts "until-found". Omit it to show the element.
	ID              = "id"
	Inert           = "inert"
	Inputmode       = "inputmode"
	Lang            = "lang"
	Popover         = "popover"
	Slot            = "slot"
	Style           = "style"
	Tabindex        = "tabindex"
	Title           = "title"
	Translate       = "translate"
	Loading         = "loading"

	// Link/Script Attributes

	As    = "as"
	Async = "async"
	// Deprecated: Use Crossorigin instead
	CrossOrigin   = "crossorigin"
	Crossorigin   = "crossorigin"
	Defer         = "defer"
	Fetchpriority = "fetchpriority"
	Href          = "href"
	Hreflang      = "hreflang"
	Imagesizes    = "imagesizes"
	Imagesrcset   = "imagesrcset"
	Integrity     = "integrity"
	Nomodule      = "nomodule"
	Nonce         = "nonce"
	Ping          = "ping"
	Rel           = "rel"
	Src           = "src"
	Target        = "target"

	// Meta Attributes

	Charset   = "charset"
	Content   = "content"
	HTTPequiv = "http-equiv" // e.g., for refresh or setting content type

	// Image/Embed Attributes

	Decoding = "decoding"
	Height   = "height"
	Width    = "width"
	// Deprecated: Use Ismap instead
	IsMap  = "ismap"
	Ismap  = "ismap"
	Srcset = "srcset"
	Usemap = "usemap"

	// Semantic Text Attributes

	Cite = "cite"
	// Deprecated: Use Datetime instead
	DateTime = "datetime"
	Datetime = "datetime"

	// Form/Input Attributes

	Accept         = "accept"
	AcceptCharset  = "accept-charset"
	Action         = "action"
	Autocapitalize = "autocapitalize"
	Autocomplete   = "autocomplete"
	Autofocus      = "autofocus"
	Capture        = "capture"
	Cols           = "cols"
	Checked        = "checked"
	Dirname        = "dirname"
	Disabled       = "disabled"
	Enctype        = "enctype"
	For            = "for"
	Form           = "form"
	Formaction     = "formaction"
	Formenctype    = "formenctype"
	Formmethod     = "formmethod"
	Formnovalidate = "formnovalidate"
	Formtarget     = "formtarget"
	Label          = "label"
	List           = "list"
	Low            = "low"
	High           = "high"
	Max            = "max"
	// Deprecated: Use Maxlength instead
	MaxLength = "maxlength"
	Maxlength = "maxlength"
	Method    = "method" // e.g., "GET", "POST"
	Min       = "min"
	Minlength = "minlength"
	Multiple  = "multiple"
	Name      = "name"
	// Deprecated: Use Novalidate instead
	NoValidate          = "novalidate"
	Novalidate          = "novalidate"
	Optimum             = "optimum"
	Pattern             = "pattern"
	Placeholder         = "placeholder"
	Popovertarget       = "popovertarget"
	Popovertargetaction = "popovertargetaction"
	Readonly            = "readonly"
	Required            = "required"
	Rows                = "rows"
	Selected            = "selected"
	Size                = "size"
	Step                = "step"
	Type                = "type"
	Value               = "value"
	Wrap                = "wrap"

	// Interactive Attributes

	Open = "open"

	// Area-Specific Attributes
	Shape  = "shape"
	Coords = "coords"

	// Miscellaneous Attributes

	Data       = "data"  // Used for the <object> element's resource URL
	DataPrefix = "data-" // Used for custom data attributes e.g., "data-custom"
	Download   = "download"
	Draggable  = "draggable"
	Role       = "role" // Used for ARIA roles
	Spellcheck = "spellcheck"

	// Table Attributes

	RowSpan = "rowspan"
	ColSpan = "colspan"
	Span    = "span"
	Scope   = "scope"
	Headers = "headers"

	// IFrame Attributes

	Allow = "allow"
	// Deprecated: Use AllowFullscreen instead
	AllowFullScreen = "allowfullscreen"
	AllowFullscreen = "allowfullscreen"
	CSP             = "csp"
	// Deprecated: Use Referrerpolicy instead
	ReferrerPolicy = "referrerpolicy"
	Referrerpolicy = "referrerpolicy"
	Sandbox        = "sandbox"
	// Deprecated: Use Srcdoc instead
	SrcDoc = "srcdoc"
	Srcdoc = "srcdoc"

	// Audio/Video Attributes

	Controls = "controls"
	Loop     = "loop"
	Muted    = "muted"
	Preload  = "preload"
	Autoplay = "autoplay"

	// Video-Specific Attributes

	Poster      = "poster"
	Playsinline = "playsinline"

	// Source Element-Specific Attributes

	Media = "media"
	Sizes = "sizes"

	// ARIA Attributes

	AriaActivedescendant = "aria-activedescendant"
	AriaAtomic           = "aria-atomic"
	AriaAutocomplete     = "aria-autocomplete"
	AriaBusy             = "aria-busy"
	AriaChecked          = "aria-checked"
	AriaColcount         = "aria-colcount"
	AriaColindex         = "aria-colindex"
	AriaControls         = "aria-controls"
	AriaCurrent          = "aria-current"
	AriaDescribedby      = "aria-describedby"
	AriaDetails          = "aria-details"
	AriaDisabled         = "aria-disabled"
	AriaErrormessage     = "aria-errormessage"
	AriaExpanded         = "aria-expanded"
	AriaFlowto           = "aria-flowto"
	AriaHaspopup         = "aria-haspopup"
	AriaHidden           = "aria-hidden"
	AriaInvalid          = "aria-invalid"
	AriaKeyshortcuts     = "aria-keyshortcuts"
	AriaLabel            = "aria-label"
	AriaLabelledby       = "aria-labelledby"
	AriaLevel            = "aria-level"
	AriaLive             = "aria-live"
	AriaModal            = "aria-modal"
	AriaMultiline        = "aria-multiline"
	AriaMultiselectable  = "aria-multiselectable"
	AriaOrientation      = "aria-orientation"
	AriaOwns             = "aria-owns"
	AriaPlaceholder      = "aria-placeholder"
	AriaPosinset         = "aria-posinset"
	AriaPressed          = "aria-pressed"
	AriaReadonly         = "aria-readonly"
	AriaRequired         = "aria-required"
	AriaRoledescription  = "aria-roledescription"
	AriaRowcount         = "aria-rowcount"
	AriaRowindex         = "aria-rowindex"
	AriaSelected         = "aria-selected"
	AriaSetsize          = "aria-setsize"
	AriaSort             = "aria-sort"
	AriaValuemax         = "aria-valuemax"
	AriaValuemin         = "aria-valuemin"
	AriaValuenow         = "aria-valuenow"
	AriaValuetext        = "aria-valuetext"
)

type Props map[string]string
