package connectwise

import (
	"encoding/json/v2"
	"fmt"
	"strconv"
	"time"
)

/*	Since these need to appear in most of the files in this package, just use the constants defined in net/http
const (
	kHttpMethodGET		= `GET`
	kHttpMethodPOST		= `POST`
	kHttpMethodPOST		= `PUT`
	kHttpMethodPATCH	= `PATCH`
	kHttpMethodDELETE	= `DELETE`
)
*/

/*	NOTE: Many of the occurrences of omitempty in the below json tags are flawed.
	Specifically a struct type has no empty value so specifying omitempty for those fileds has no effect.
	This can be solved if needed by specifying as the type a pointer to the struct.
	In that case a nil pointer would be considered "empty".  -TY 2020-04-04
	ADDENDUM 2026:
		The omitzero tag (introduced in Go 1.24) solves this hassle.
*/
// preliminary objects referenced in Company, CompanySite, Contacts
type TCompanyType struct {
	ID		int32	`json:"id"`		//	integer($int32)
	Name	string	`json:"name"`	//	string		//	Max length: 50;
	//	There are many more fields, but the above is all we need for now.
}
type TCompanyTypeReference struct {
	ID		int32	`json:"id"`
	Name	string	`json:"name,omitempty"`
	Info	struct {
		TypeHref	string	`json:"type_href"`
	} `json:"_info"`
}

type TMarketDescription struct {
	ID		int32	`json:"id"`		//	id		integer($int32)
	Name	string	`json:"name"`	//	name*	string		Max length: 50;
									//	_info	{...}
}
type tMarketDescriptionReference struct {
	ID		int32	`json:"id"`		//	id		integer($int32)
	Name	string	`json:"name"`	//	name*	string			//	Max length: 50;
	Info	struct {				//	_info	{...}
		MarketHref	string	`json:"Market_href"`
	} `json:"_info"`
}

type TUserDefinedField struct {
	ID		int32	`json:"id"`			//	integer($int32)					//	Id of the custom user defined field
	PodID	int32	`json:"podId"`		//	integer($int32) nullable: true	//	Id of the Pod where the custom field will be placed
	Caption	string	`json:"caption"`	//	Field caption Max length: 25;
	//	There are many more fields, but the above is all we need for now.
}

type TCustomFieldValue struct {
	ID					int32	`json:"id"`					//	id					integer($int32)	//	nullable: true
	Caption				string	`json:"caption"`			//	caption				string
	Type				string	`json:"type"`				//	type				string			//	nullable: true	Enum:[ TextArea, Button, Currency, Date, Hyperlink, IPAddress, Checkbox, Number, Percent, Text, Password ]
	EntryMethod			string	`json:"entryMethod"`		//	entryMethod			string			//	nullable: true	Enum:[ Date, EntryField, List, Option ]
	NumberOfDecimals	int32	`json:"numberOfDecimals"`	//	numberOfDecimals	integer($int32)	//	nullable: true
	Value				any		`json:"value"`				//	value	{...}
}

type TCommunicationType struct {
	ID			int32	`json:"id"`				//	id				integer($int32)
	Description	string	`json:"description"`	//	description*	string
	DefaultFlag	bool	`json:"defaultFlag"`	//	defaultFlag		boolean		nullable: true
	//	There are many more fields, but the above is all we need for now.
	/*
	//	At least one flag is required to be true -- phone, fax, or email
	phoneFlag		boolean		nullable: true
	faxFlag			boolean		nullable: true
	emailFlag		boolean		nullable: true
	//	Exchange Xref required if phone or fax
	exchangeXref	string		Max length: 50;
	iphoneXref*		string		Max length: 50;
	androidXref*	string		Max length: 50;
	//	Google Xref required if phone or fax
	googleXref		string		Max length: 50;
	_info			{...}
	*/
}
type tCommunicationTypeReference struct {
	ID		int32	`json:"id"`		//	id		integer($int32)	nullable: true
	Name	string	`json:"name"`	//	name	string
/*	Info	struct {				//	_info	{...}
	} `json:"_info"`
*/
}

type TCurrency struct {
	ID			int32	`json:"id"`		//	id	integer($int32)
	//	There are many more fields, but the above is all we need for now.
	/*
	currencyIdentifier*		string			Max length: 10;
	name*					string			Max length: 50;
	symbol					string			Max length: 10;
	displayIdFlag			boolean			nullable: true
	displaySymbolFlag		boolean			nullable: true
	currencyCode			CurrencyCodeReference{...}
	thousandsSeparator		string			Max length: 1;
	decimalSeparator		string			Max length: 1;
	negativeParenthesesFlag	boolean			nullable: true
	rightAlign				boolean			nullable: true
	numberOfDecimals		integer($int32)	nullable: true
	reportFormat			string
	_info					{...}
	*/
}
type tCurrencyReference struct {
	ID			int32	`json:"id"`	//	id	integer($int32)	nullable: true
	//	There are many more fields, but the above is all we need for now.
	/*
	symbol					string
	currencyCode			string
	decimalSeparator		string
	numberOfDecimals		integer($int32)
	thousandsSeparator		string
	negativeParenthesesFlag	boolean
	displaySymbolFlag		boolean
	currencyIdentifier		string
	displayIdFlag			boolean
	rightAlign				boolean
	name					string
	_info					{...}
	*/
}

type TCountry struct {
	ID			int32				`json:"id"`			//	id			integer($int32)
	Name		string				`json:"name"`		//	name*		string			Max length: 50;
	Currency	tCurrencyReference	`json:"currency"`	//	currency	CurrencyReference
	//	There are many more fields, but the above is all we need for now.
	/*
	defaultFlag				boolean			nullable: true
	cityCaption				string			Max length: 25;
	stateCaption			string			Max length: 25;
	zipCaption				string			Max length: 25;
	zipMinimumLength		integer($int32)	nullable: true
	dialingPrefix			string			Max length: 5;
	addressFormat			AddressFormatReference
	countryCode				string			Max length: 2;
	localizationCaptionOne	string			Max length: 25;
	localizationValueOne	string			Max length: 50;
	_info					{...}
	*/
}
type tCountryReference struct {
	ID		int32	`json:"id,omitzero"`	//	id			integer($int32)	nullable: true
											//	identifier	string
	Name	string	`json:"name"`			//	name		string
	Info	struct {
		CountryHref string `json:"country_href"`
	} `json:"_info"`
}

type TState struct {
	ID			int32				`json:"id"`			//	id			integer($int32)
	Identifier	string				`json:"identifier"`	//	identifier*	string			Max length: 50;
	Name		string				`json:"name"`		//	name*		string			Max length: 50;
	CountryRef	tCountryReference	`json:"country"`	//	country		CountryReference
/*	Info		struct {								//	_info		{...}
	} `json:"_info"`
*/
}
type tStateReference struct {
	ID			int32	`json:"id,omitzero"`	//	id			integer($int32) nullable: true
	Identifier	string	`json:"identifier"`		//	identifier	string
	Name		string	`json:"name"`			//	name		string
/*	Info		struct {						//	_info		{...}
	} `json:"_info"`
*/
}

type TContactDepartment struct {
	ID		int32	`json:"id"`		//	id		integer($int32)
	Name	string	`json:"name"`	//	name*	string			Max length: 30;
/*	Info		struct {			//	_info	{...}
	} `json:"_info"`
*/
}
type tContactDepartmentReference struct {
	ID		int32	`json:"id"`		//	id		integer($int32)	nullable: true
	Name	string	`json:"name"`	//	name	string
	Info	struct {				//	_info
		DepartmentHref string `json:"department_href"`
	} `json:"_info"`
}

type TCompanyNoteType struct {
	ID			int32	`json:"id"`				//	id			integer($int32)
	Identifier	string	`json:"identifier"`		//	identifier	string	Max length: 15;
	Name		string	`json:"name"`			//	name*		string	Max length: 50;
	DefaultFlag	bool	`json:"defaultFlag"`	//	defaultFlag	boolean	nullable: true
	ImportFlag	bool	`json:"importFlag"`		//	importFlag	boolean	nullable: true
/*	Info		struct {						//	_info		{...}
	} `json:"_info"`
*/
}
type tNoteTypeReference struct {
	ID		int32	`json:"id"`		//	id		integer($int32)	nullable: true
	Name	string	`json:"name"`	//	name	string
/*	Info		struct {			//	_info	{...}
	} `json:"_info"`
*/
}

type TContactNote struct {
	ID				int32				`json:"id"`			//	id			integer($int32)
	ContactId		int32				`json:"contactId"`	//	contactId	integer($int32)	nullable: true
	Text			string				`json:"text"`		//	text*		string
	Type			tNoteTypeReference	`json:"type"`		//	type		NoteTypeReference
	Flagged			bool				`json:"flagged"`	//	flagged		boolean			nullable: true
	EnteredBy		string				`json:"enteredBy"`	//	enteredBy	string
//	CustomFields	[]TCustomFieldValue	`json:"customFields"`
/*	Info			struct {								//	_info		{...}
	} `json:"_info"`
*/
}
type TCompanyTypeAssociation struct {
	ID		int32					`json:"id"`			//	id		integer($int32)
	Type	TCompanyTypeReference	`json:"type"`		//	type	TCompanyTypeReference
	Company	tCompanyReference		`json:"company"`	//	company	tCompanyReference
														//	_info	{...}
}

//Company is a struct to hold the unmarshaled JSON data when making a call to the Company API
//type CompanyBase struct {
type Company struct {
	ID         int32  `json:"id"`
	Identifier string `json:"identifier"`
	Name       string `json:"name"`
	Status     struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
		Info struct {
			StatusHref string `json:"status_href"`
		} `json:"_info"`
	} `json:"status"`
	AddressLine1 string `json:"addressLine1"`
	AddressLine2 string `json:"addressLine2"`
	City         string `json:"city"`
	State        string `json:"state"`
	Zip          string `json:"zip"`
	Country	tCountryReference	`json:"country"`
	PhoneNumber string `json:"phoneNumber"`
	FaxNumber   string `json:"faxNumber"`
	Website     string `json:"website"`
	Territory   struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
		Info struct {
			LocationHref string `json:"location_href"`
		} `json:"_info"`
	} `json:"territory"`
	Market	tMarketDescriptionReference	`json:"market"`
	AccountNumber  string `json:"accountNumber"`
	DefaultContact struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
		Info struct {
			ContactHref string `json:"contact_href"`
		} `json:"_info"`
	} `json:"defaultContact"`
	DateAcquired      time.Time `json:"dateAcquired"`
	AnnualRevenue     float64   `json:"annualRevenue"`
	NumberOfEmployees int32     `json:"numberOfEmployees"`
	TimeZoneSetup     struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
		Info struct {
			TimeZoneSetupHref string `json:"timeZoneSetup_href"`
		} `json:"_info"`
	} `json:"timeZoneSetup"`
	LeadFlag          bool   `json:"leadFlag"`
	UnsubscribeFlag   bool   `json:"unsubscribeFlag"`
	UserDefinedField1 string `json:"userDefinedField1"`
	UserDefinedField2 string `json:"userDefinedField2"`
	UserDefinedField3 string `json:"userDefinedField3"`
	UserDefinedField4 string `json:"userDefinedField4"`
	UserDefinedField5 string `json:"userDefinedField5"`
	VendorIdentifier  string `json:"vendorIdentifier"`
	TaxIdentifier     string `json:"taxIdentifier"`
	TaxCode           struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
		Info struct {
			TaxCodeHref string `json:"taxCode_href"`
		} `json:"_info"`
	} `json:"taxCode"`
	BillingTerms struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"billingTerms"`
	BillToCompany	tCompanyReference	`json:"billToCompany"`
	BillingSite		tSiteReference		`json:"billingSite"`
	BillingContact struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
		Info struct {
			ContactHref string `json:"contact_href"`
		} `json:"_info"`
	} `json:"billingContact"`
	InvoiceDeliveryMethod struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"invoiceDeliveryMethod"`
	InvoiceToEmailAddress string `json:"invoiceToEmailAddress"`
	DeletedFlag           bool   `json:"deletedFlag"`
	MobileGUID            string `json:"mobileGuid"`

//	TypeIds               []int  `json:"typeIds"`	//<<<<	Does this actually work for writing?
													//		The CW documentation says it should be `json:"types"`
	Types	[]TCompanyTypeReference	`json:"types"`

	Site	tSiteReference			`json:"site"`
	Info                  struct {
		LastUpdated        time.Time `json:"lastUpdated"`
		UpdatedBy          string    `json:"updatedBy"`
		DateEntered        time.Time `json:"dateEntered"`
		EnteredBy          string    `json:"enteredBy"`
		ContactsHref       string    `json:"contacts_href"`
		AgreementsHref     string    `json:"agreements_href"`
		TicketsHref        string    `json:"tickets_href"`
		OpportunitiesHref  string    `json:"opportunities_href"`
		ActivitiesHref     string    `json:"activities_href"`
		ProjectsHref       string    `json:"projects_href"`
		ConfigurationsHref string    `json:"configurations_href"`
		OrdersHref         string    `json:"orders_href"`
		DocumentsHref      string    `json:"documents_href"`
		SitesHref          string    `json:"sites_href"`
		TeamsHref          string    `json:"teams_href"`
		ReportsHref        string    `json:"reports_href"`
		NotesHref          string    `json:"notes_href"`
	} `json:"_info"`
	CustomFields	[]TCustomFieldValue	`json:"customFields"`
}
/*
type Company struct {
			CompanyBase
	Types	[]TCompanyTypeReference	`json:"types"`
}
type CompanyPOST struct {
			CompanyBase
	TypeIds	[]int32					`json:"types"`	//	POST only
}
*/
type tCompanyReference struct {
	ID			int32	`json:"id"`			//	id			integer($int32)	nullable: true
	Identifier	string	`json:"identifier,omitempty"`	//	identifier	string
	Name		string	`json:"name,omitempty"`		//	name		string
	Info		struct {					//	_info
		CompanyHref	string	`json:"company_href"`
		MobileGUID	string	`json:"mobileGuid,omitempty"`
	} `json:"_info"`
}

type CompanyStatus struct {
	ID                   int    `json:"id"`
	Name                 string `json:"name"`
	DefaultFlag          bool   `json:"defaultFlag"`
	InactiveFlag         bool   `json:"inactiveFlag"`
	NotifyFlag           bool   `json:"notifyFlag"`
	DisallowSavingFlag   bool   `json:"disallowSavingFlag"`
	NotificationMessage  string `json:"notificationMessage,omitempty"`
	CustomNoteFlag       bool   `json:"customNoteFlag"`
	CancelOpenTracksFlag bool   `json:"cancelOpenTracksFlag"`
	Info                 struct {
		LastUpdated time.Time `json:"lastUpdated"`
		UpdatedBy   string    `json:"updatedBy"`
	} `json:"_info"`
}

type CompanyTeamMember struct {
	ID      int `json:"id"`
	Company	tCompanyReference	`json:"company"`
	TeamRole struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
		Info struct {
			TeamroleHref string `json:"teamrole_href"`
		} `json:"_info"`
	} `json:"teamRole"`
	LocationID     int `json:"locationId"`
	BusinessUnitID int `json:"businessUnitId"`
	Member         struct {
		ID         int    `json:"id"`
		Identifier string `json:"identifier"`
		Name       string `json:"name"`
		Info       struct {
			MemberHref string `json:"member_href"`
		} `json:"_info"`
	} `json:"member"`
	AccountManagerFlag bool `json:"accountManagerFlag"`
	TechFlag           bool `json:"techFlag"`
	SalesFlag          bool `json:"salesFlag"`
	Info               struct {
		LastUpdated time.Time `json:"lastUpdated"`
		UpdatedBy   string    `json:"updatedBy"`
		DateEntered time.Time `json:"dateEntered"`
		EnteredBy   string    `json:"enteredBy"`
	} `json:"_info"`
}

type CompanySite struct {
	ID           int32  `json:"id"`
	Name         string `json:"name"`
	AddressLine1 string `json:"addressLine1"`
	AddressLine2 string `json:"addressLine2"`
	City         string `json:"city"`
//	State        string `json:"state"`	//	this does not appear in the JSON.  It has stateReference struct instead.
	State	tStateReference		`json:"stateReference"`
	Zip          string `json:"zip"`
	Country	tCountryReference	`json:"country"`
	AddressFormat        string  `json:"addressFormat"`
	PhoneNumber          string  `json:"phoneNumber"`
	FaxNumber            string  `json:"faxNumber"`
	TaxCodeID            int     `json:"taxCodeId,omitzero"`
	ExpenseReimbursement float64 `json:"expenseReimbursement"`
	PrimaryAddressFlag   bool    `json:"primaryAddressFlag"`
	DefaultShippingFlag  bool    `json:"defaultShippingFlag"`
	DefaultBillingFlag   bool    `json:"defaultBillingFlag"`
	DefaultMailingFlag   bool    `json:"defaultMailingFlag"`
	InactiveFlag         bool    `json:"inactiveFlag"`
	MobileGUID           string  `json:"mobileGuid"`
	TimeZone             struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
		Info struct {
			TimeZoneSetupHref string `json:"timeZoneSetup_href"`
		} `json:"_info"`
	} `json:"timeZone"`
	Company	tCompanyReference	`json:"company"`
	Info struct {
		LastUpdated time.Time `json:"lastUpdated"`
		UpdatedBy   string    `json:"updatedBy"`
		DateEntered time.Time `json:"dateEntered"`
		EnteredBy   string    `json:"enteredBy"`
	} `json:"_info"`
	Calendar struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
		Info struct {
			CalendarHref string `json:"calendar_href"`
		} `json:"_info"`
	} `json:"calendar"`
//	CustomFields	[]TCustomFieldValue	`json:"customFields"`
}
type tSiteReference struct {
	ID		int32	`json:"id,omitzero"`	//	id		integer($int32)	nullable: true
	Name	string	`json:"name"`			//	name	string
	Info	struct {						//	_info
		SiteHref	string	`json:"site_href,omitempty"`
		MobileGUID	string	`json:"mobileGuid,omitempty"`
	} `json:"_info"`
}

type Contact struct {
	ID        int32  `json:"id"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName,omitempty"`
	Company	tCompanyReference	`json:"company"`
	Site	tSiteReference		`json:"site"`
	InactiveFlag           bool   `json:"inactiveFlag"`
	Title                  string `json:"title,omitempty"`
	MarriedFlag            bool   `json:"marriedFlag"`
	ChildrenFlag           bool   `json:"childrenFlag"`
	PortalSecurityLevel    int    `json:"portalSecurityLevel,omitzero"`
	DisablePortalLoginFlag bool   `json:"disablePortalLoginFlag,omitzero"`
	UnsubscribeFlag        bool   `json:"unsubscribeFlag"`
	MobileGUID             string `json:"mobileGuid"`
	DefaultBillingFlag     bool   `json:"defaultBillingFlag"`
	DefaultFlag            bool   `json:"defaultFlag"`
	CommunicationItems	[]TContactCommunicationItem	`json:"communicationItems,omitempty"`
	TypeIds []any    `json:"typeIds"`					//<<<<	same situation as in the Company struct?
	Info    struct {
		LastUpdated        string `json:"lastUpdated"`
		UpdatedBy          string `json:"updatedBy"`
		CommunicationsHref string `json:"communications_href"`
		NotesHref          string `json:"notes_href"`
		TracksHref         string `json:"tracks_href"`
		PortalSecurityHref string `json:"portalSecurity_href"`
		ActivitiesHref     string `json:"activities_href"`
		DocumentsHref      string `json:"documents_href"`
		ConfigurationsHref string `json:"configurations_href"`
		TicketsHref        string `json:"tickets_href"`
		OpportunitiesHref  string `json:"opportunities_href"`
		ProjectsHref       string `json:"projects_href"`
		ImageHref          string `json:"image_href"`
	} `json:"_info"`
	AddressLine1 string `json:"addressLine1,omitempty"`
	City         string `json:"city,omitempty"`
	State        string `json:"state,omitempty"`
	Zip          string `json:"zip,omitempty"`
	Department	tContactDepartmentReference	`json:"department"`
	RelationshipOverride string `json:"relationshipOverride,omitempty"`
	School               string `json:"school,omitempty"`
	NickName             string `json:"nickName,omitempty"`
	SignificantOther     string `json:"significantOther,omitempty"`
	Relationship         struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
		Info struct {
			RelationshipHref string `json:"relationship_href"`
		} `json:"_info"`
	} `json:"relationship"`
	Gender string `json:"gender,omitempty"`
	CustomFields	[]TCustomFieldValue	`json:"customFields"`
}

type ContactCommunication struct {
	ID					int32						`json:"id"`						//	id					integer($int32)
	ContactID			int32						`json:"contactId,omitzero"`		//	contactId			integer($int32)	nullable: true
	Type				tCommunicationTypeReference	`json:"type"`					//	type				CommunicationTypeReference
	Value				string						`json:"value"`					//	value*				string			Max length: 250;
	Extension			string						`json:"extension,omitempty"`	//	extension			string			Max length: 15;
	DefaultFlag			bool						`json:"defaultFlag"`			//	defaultFlag			boolean			nullable: true
	MobileGUID			string						`json:"mobileGuid,omitempty"`	//	mobileGuid			string($uuid)	nullable: true
	CommunicationType	string						`json:"communicationType"`		//	communicationType	string			nullable: true	Enum:[ Email, Fax, Phone ]
	Domain				string						`json:"domain,omitempty"`		//	domain				string
	Info				struct {													//	_info				{...}
		LastUpdated			time.Time	`json:"lastUpdated"`
		UpdatedBy			string		`json:"updatedBy"`
		ContactMobileGUID	string		`json:"contactMobileGuid"`
	} `json:"_info"`
}
type TContactCommunicationItem struct {
	ID					int32						`json:"id"`						//	id					integer($int32)
	Type				tCommunicationTypeReference	`json:"type"`					//	type				CommunicationTypeReference
	Value				string						`json:"value"`					//	value*				string			Max length: 250;
	Extension			string						`json:"extension,omitempty"`	//	extension			string			Max length: 15;
	DefaultFlag			bool						`json:"defaultFlag"`			//	defaultFlag			boolean			nullable: true
	Domain				string						`json:"domain,omitempty"`		//	domain				string
	CommunicationType	string						`json:"communicationType"`		//	communicationType	string			nullable: true	Enum:[ Email, Fax, Phone ]
}

//CompanyCount returns the number of companies in ConnectWise
func (cw *Site) CompanyCount() (int32, error) {
	pRequest := cw.NewRequest(`/company/companies/count`, `GET`, nil)
	err := pRequest.Do()
	if err != nil {
		return 0, fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	count := &Count{}
	err = json.Unmarshal(pRequest.Body, count)
	if err != nil {
		return 0, fmt.Errorf(`failed to unmarshal body into struct: %w`, err)
	}

	return count.Count, nil
}

//GetCompanyByName expects an exact match, perhaps an improvement could be made to support wildcard characters.
//Will return a pointer to a Company
func (cw *Site) GetCompanyByName(companyName string) (*Company, error) {
	pRequest := cw.NewRequest(`/company/companies`, `GET`, nil)
	pRequest.URLValues.Add(`conditions`, fmt.Sprintf(`name="%s"`, companyName))

	err := pRequest.Do()
	if err != nil {
		return nil, fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

//	fmt.Println(string(pRequest.Body))	//	DEBUG

	co := &[]Company{}
	err = json.Unmarshal(pRequest.Body, co)
	if err != nil {
		return nil, fmt.Errorf(`failed to unmarshal body into struct: %w`, err)
	}
	if len(*co) == 0 {
		return nil, fmt.Errorf(`connectwise returned no results for %s`, companyName)
	}

	//This endpoint always returns a JSON array, but given the condition we apply, we can safely just return the first and only item in the array
	return &(*co)[0], nil
}

//GetCompanyByIdentifier expects an exact match, perhaps an improvement could be made to support wildcard characters.
//Accepts a company identifier/shortname
//Will return a pointer to a Company
func (cw *Site) GetCompanyByIdentifier(companyIdentifier string) (*Company, error) {
	pRequest := cw.NewRequest(`/company/companies`, `GET`, nil)
	pRequest.URLValues.Add(`conditions`, fmt.Sprintf(`identifier="%s"`, companyIdentifier))

	err := pRequest.Do()
	if err != nil {
		return nil, fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

//	fmt.Println(string(pRequest.Body))	//	DEBUG

	co := &[]Company{}
	err = json.Unmarshal(pRequest.Body, co)
	if err != nil {
		return nil, fmt.Errorf(`failed to unmarshal body into struct: %w`, err)
	}
	if len(*co) == 0 {
		return nil, fmt.Errorf(`connectwise returned no results for %s`, companyIdentifier)
	}

	//This endpoint always returns a JSON array, but given the condition we apply, we can safely just return the first and only item in the array
	return &(*co)[0], nil
}

//GetCompanyByID expects the Connectwise Company ID and returns a pointer to a Company
//Does not return a slice like GetCompanyByName as the ID will only ever have one match
func (cw *Site) GetCompanyByID(companyID int32) (*Company, error) {
	pRequest := cw.NewRequest(fmt.Sprintf(`/company/companies/%d`, companyID), `GET`, nil)
	err := pRequest.Do()
	if err != nil {
		return nil, fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

//	fmt.Println(string(pRequest.Body))	//	DEBUG

	co := &Company{}
	err = json.Unmarshal(pRequest.Body, co)
	if err != nil {
		return nil, fmt.Errorf(`failed to unmarshal body into struct: %w`, err)
	}

	return co, nil
}

func (cw *Site) GetCompanyStatuses() (*[]CompanyStatus, error) {
	pRequest := cw.NewRequest(`/company/companies/statuses`, `GET`, nil)
	err := pRequest.Do()
	if err != nil {
		return nil, fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	costat := &[]CompanyStatus{}
	err = json.Unmarshal(pRequest.Body, costat)
	if err != nil {
		return nil, fmt.Errorf(`failed to unmarshal body into struct: %w`, err)
	}

	return costat, nil
}

func (cw *Site) GetCompanyTeamMembers(companyID int) (*[]CompanyTeamMember, error) {
	pRequest := cw.NewRequest(fmt.Sprintf(`/company/companies/%d/teams`, companyID), `GET`, nil)
	err := pRequest.Do()
	if err != nil {
		return nil, fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	teamMembers := &[]CompanyTeamMember{}
	err = json.Unmarshal(pRequest.Body, teamMembers)
	if err != nil {
		return nil, fmt.Errorf(`failed to unmarshal body into struct: %w`, err)
	}

	return teamMembers, nil
}

func (cw *Site) GetCompanySites(companyID int32) (*[]CompanySite, error) {
	pRequest := cw.NewRequest(fmt.Sprintf(`/company/companies/%d/sites`, companyID), `GET`, nil)
	err := pRequest.Do()
	if err != nil {
		return nil, fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

//	fmt.Println(string(pRequest.Body))	//	DEBUG

	companySite := &[]CompanySite{}
	err = json.Unmarshal(pRequest.Body, companySite)
	if err != nil {
		return nil, fmt.Errorf(`failed to unmarshal body into struct: %w`, err)
	}

	return companySite, nil

}

func (cw *Site) GetContactByID(contactID int32) (*Contact, error) {
	pRequest := cw.NewRequest(fmt.Sprintf(`/company/contacts/%d`, contactID), `GET`, nil)
	err := pRequest.Do()
	if err != nil {
		return nil, fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

//	fmt.Println(string(pRequest.Body))	//	DEBUG

	contact := &Contact{}
	err = json.Unmarshal(pRequest.Body, contact)
	if err != nil {
		return nil, fmt.Errorf(`failed to unmarshal body into struct: %w`, err)
	}

	return contact, nil
}

func (cw *Site) NewContact(contact *Contact) (*Contact, error) {
	jsonContact, err := json.Marshal(contact)
	if err != nil {
		return nil, fmt.Errorf(`could not marshal json data: %w`, err)
	}

	pRequest := cw.NewRequest(`/company/contacts`, `POST`, jsonContact)
	err = pRequest.Do()
	if err != nil {
		return nil, fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	contact = &Contact{}
	err = json.Unmarshal(pRequest.Body, contact)
	if err != nil {
		return nil, fmt.Errorf(`failed to unmarshal body into struct: %w`, err)
	}

	return contact, nil
}

func (cw *Site) UpdateContact(contact *Contact) (*Contact, error) {
	jsonContact, err := json.Marshal(contact)
	if err != nil {
		return nil, fmt.Errorf(`could not marshal json data: %w`, err)
	}

	pRequest := cw.NewRequest(fmt.Sprintf(`/company/contacts/%d`, contact.ID), `PUT`, jsonContact)
	err = pRequest.Do()
	if err != nil {
		return nil, fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	contact = &Contact{}
	err = json.Unmarshal(pRequest.Body, contact)
	if err != nil {
		return nil, fmt.Errorf(`failed to unmarshal body into struct: %w`, err)
	}

	return contact, nil
}

func (cw *Site) GetContactCommunicationsByContactID(contactID, communicationID int) (*[]ContactCommunication, error) {
	pRequest := cw.NewRequest(fmt.Sprintf(`/company/contacts/%d/communications`, contactID), `GET`, nil)
	err := pRequest.Do()
	if err != nil {
		return nil, fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	communications := &[]ContactCommunication{}
	err = json.Unmarshal(pRequest.Body, communications)
	if err != nil {
		return nil, fmt.Errorf(`failed to unmarshal body into struct: %w`, err)
	}

	return communications, nil
}

func (cw *Site) NewContactCommunication(communication *ContactCommunication) (*ContactCommunication, error) {
	jsonCommunication, err := json.Marshal(communication)
	if err != nil {
		return nil, fmt.Errorf(`could not marshal json data: %w`, err)
	}

	pRequest := cw.NewRequest(fmt.Sprintf(`/company/contacts/%d/communications`, communication.ContactID), `POST`, jsonCommunication)
	err = pRequest.Do()
	if err != nil {
		return nil, fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	communication = &ContactCommunication{}
	err = json.Unmarshal(pRequest.Body, communication)
	if err != nil {
		return nil, fmt.Errorf(`failed to unmarshal body into struct: %w`, err)
	}

	return communication, nil
}

func (cw *Site) SearchCompanyByName(name string) (*[]Company, error) {
	pRequest := cw.NewRequest(`/company/companies`, `GET`, nil)
	pRequest.URLValues.Add(`conditions`, fmt.Sprintf(`name contains "%s"`, name))
	pRequest.URLValues.Add(`pageSize`, `40`)
	pRequest.URLValues.Add(`fields`, `id,name`)	//	WARNING: there can be no space after the comma separating field names!
	err := pRequest.Do()
	if err != nil {
		return nil, fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	companies := &[]Company{}
	err = json.Unmarshal(pRequest.Body, companies)
	if err != nil {
		return nil, fmt.Errorf(`failed to unmarshal body into struct: %w`, err)
	}

	return companies, nil
}


/*	ADDENDUM TY @ IMT 2020-02-23
Gosh it would sure be swell to write a handy "Conditions" type whereby individual conditions
can be appended to an internal slice as {field=, operation=, value=}, and passed to this function.
Then a method attached to that type would be called here to compose the full conditions string.

But for now, since we're in a rush and we don't yet need a wide variety of conditions,
we'll just let this method accept a finished "conditions" string composed by the caller.

Also for the three ByConditions() methods, the parameter should be one of:
	"conditions"
	"childConditions"
	"customFieldConditions"
It would be nice if this SDK defined those string constants.
*/
//GetCompanyCountByConditions returns the number of companies in ConnectWise matching the passed criteria
func (cw *Site) GetCompanyCountByConditions(mParams map[string]string) (count int32, err error) {
	pRequest := cw.NewRequest(`/company/companies/count`, `GET`, nil)
	for k,v := range mParams {
		pRequest.URLValues.Add(k, v)
	}

	if err = pRequest.Do(); nil == err {
//		fmt.Println(string(pRequest.Body))	//	DEBUG

		pCount := new(Count)
		if err = json.Unmarshal(pRequest.Body, pCount); nil == err {
			count = pCount.Count
		} else {
			err = fmt.Errorf(`failed to unmarshal body JSON into Count struct: %w`, err)
		}
	} else {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}

//	if not paging, pass 1 for the page parameter
/*	Note this uses the older Navigable paging.
	See https://developer.connectwise.com/Products/ConnectWise_PSA/Developer_Guide#Pagination

	The newer forward-only paging is more efficient, but requires writing a KVP `pagination-type: forward-only`
	to the request header, and reading the KVP having key=`Link` from the response header and parsing it's value
	to get the value of the pageId query parameter for the next call.
*/
func (cw *Site) GetCompaniesByConditions(mParams map[string]string, page uint) (xCompanies []Company, err error) {
	pRequest := cw.NewRequest(`/company/companies`, `GET`, nil)
	for k,v := range mParams {
		pRequest.URLValues.Add(k, v)
	}
	pRequest.URLValues.Add(`pageSize`, `1000`)
	pRequest.URLValues.Add(`page`, strconv.FormatUint(uint64(page), 10))

	if err = pRequest.Do(); nil == err {
//		fmt.Println(string(pRequest.Body))	//	DEBUG

		/*	Set initial capacity of xCompanies to 1 because for our current use case the condition should yield only 1 company.
			However if a caller passes a condition that yields more than 1 company, the append() inside json.Unmarshal()
			will automatically increase the capacity as needed (at the expense of a reallocation and block move).
		*/
		xCompanies = make([]Company, 0, 1)
		if err = json.Unmarshal(pRequest.Body, &xCompanies); nil != err {
			err = fmt.Errorf(`failed to unmarshal body JSON into slice of Company structs: %w`, err)
		}
	} else {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}

func (cw *Site) GetCompanySitesByCompanyIDAndConditions(companyID int32, mParams map[string]string) (xCompanySites []CompanySite, err error) {
	pRequest := cw.NewRequest(fmt.Sprintf(`/company/companies/%d/sites`, companyID), `GET`, nil)
	for k,v := range mParams {
		pRequest.URLValues.Add(k, v)
	}
	pRequest.URLValues.Add(`pageSize`, `1000`)

	if err = pRequest.Do(); nil == err {
//		fmt.Println(string(pRequest.Body))	//	DEBUG

		/*	Set initial capacity of xCompanySites to 1 because for our current use case the condition will yield only 1 site.
			However if a caller passes a condition that yields more than 1 site, the append() inside json.Unmarshal()
			will automatically increase the capacity as needed (at the expense of a reallocation and block move).
		*/
		xCompanySites = make([]CompanySite, 0, 1)
		if err = json.Unmarshal(pRequest.Body, &xCompanySites); nil != err {
			err = fmt.Errorf(`failed to unmarshal body JSON into slice of CompanySite structs: %w`, err)
		}
	} else {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}

func (cw *Site) GetContactsByConditions(mParams map[string]string) (xContacts []Contact, err error) {
	pRequest := cw.NewRequest(`/company/contacts`, `GET`, nil)
	for k,v := range mParams {
		pRequest.URLValues.Add(k, v)
	}

	if err = pRequest.Do(); nil == err {
//		fmt.Println(string(pRequest.Body))	//	DEBUG

		/*	Set initial capacity of xContacts to 1 because for our current use case the condition will yield only 1 contact.
			However if a caller passes a condition that yields more than 1 contact, the append() inside json.Unmarshal()
			will automatically increase the capacity as needed (at the expense of a reallocation and block move).
		*/
		xContacts = make([]Contact, 0, 1)
		if err = json.Unmarshal(pRequest.Body, &xContacts); nil != err {
			err = fmt.Errorf(`failed to unmarshal body JSON into slice of Contact structs: %w`, err)
		}
	} else {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}

func (cw *Site) GetCompanySiteByCompanyAndCompanySiteIDs(companyID int32, companySiteID int32) (pCompanySite *CompanySite, err error) {
	pRequest := cw.NewRequest(fmt.Sprintf(`/company/companies/%d/sites/%d`, companyID, companySiteID), `GET`, nil)

	if err = pRequest.Do(); nil == err {
//		fmt.Println(string(pRequest.Body))	//	DEBUG

		pCompanySite = new(CompanySite)
		if err = json.Unmarshal(pRequest.Body, pCompanySite); nil != err {
			err = fmt.Errorf(`failed to unmarshal body JSON into CompanySite struct: %w`, err)
		}
	} else {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}

func (cw *Site) NewCompany(pCompanyIn *Company) (pCompanyOut *Company, err error) {
	//func Marshal(v any) ([]byte, error)
	var xBytes []byte
	if xBytes, err = json.Marshal(pCompanyIn); nil == err {
//		fmt.Println(string(xBytes))	//	DEBUG

		pRequest := cw.NewRequest(`/company/companies`, `POST`, xBytes)
		if err = pRequest.Do(); nil == err {
			pCompanyOut = new(Company)
			if err = json.Unmarshal(pRequest.Body, pCompanyOut); nil != err {
				err = fmt.Errorf(`failed to unmarshal body JSON into Company struct: %w`, err)
			}
		} else {
			err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
		}
	} else {
		err = fmt.Errorf(`failed to marshal Company struct to JSON: %w`, err)
	}

	return
}

func (cw *Site) NewCompanySite(companyID int32, pSiteIn *CompanySite) (pSiteOut *CompanySite, err error) {
	//func Marshal(v any) ([]byte, error)
	var xBytes []byte
	if xBytes, err = json.Marshal(pSiteIn); nil == err {
		pRequest := cw.NewRequest(fmt.Sprintf(`/company/companies/%d/sites`, companyID), `POST`, xBytes)
		if err = pRequest.Do(); nil == err {
			pSiteOut = new(CompanySite)
			if err = json.Unmarshal(pRequest.Body, pSiteOut); nil != err {
				err = fmt.Errorf(`failed to unmarshal body JSON into CompanySite struct: %w`, err)
			}
		} else {
			err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
		}
	} else {
		err = fmt.Errorf(`failed to marshal CompanySite struct to JSON: %w`, err)
	}

	return
}

func (cw *Site) PatchCompany(companyID int32, xPatches []PatchString) (pCompany *Company, err error) {
	var xBytes []byte
	if xBytes, err = json.Marshal(&xPatches); nil == err {
		pRequest := cw.NewRequest(fmt.Sprintf(`/company/companies/%d`, companyID), `PATCH`, xBytes)
		if err = pRequest.Do(); nil == err {
			pCompany = new(Company)
			if err = json.Unmarshal(pRequest.Body, pCompany); nil != err {
				err = fmt.Errorf(`failed to unmarshal body JSON into Company struct: %w`, err)
			}
		} else {
			err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
		}
	} else {
		return nil, fmt.Errorf(`failed to marshal patch slice to JSON: %w`, err)
	}

	return
}

func (cw *Site) PatchCompanySite(companyID int32, companySiteID int32, xPatches []PatchString) (pCompanySite *CompanySite, err error) {
	var xBytes []byte
	if xBytes, err = json.Marshal(&xPatches); nil == err {
		pRequest := cw.NewRequest(fmt.Sprintf(`/company/companies/%d/sites/%d`, companyID, companySiteID), `PATCH`, xBytes)
		if err = pRequest.Do(); nil == err {
			pCompanySite = new(CompanySite)
			if err = json.Unmarshal(pRequest.Body, pCompanySite); nil != err {
				err = fmt.Errorf(`failed to unmarshal body JSON into CompanySite struct: %w`, err)
			}
		} else {
			err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
		}
	} else {
		return nil, fmt.Errorf(`failed to marshal patch slice to JSON: %w`, err)
	}

	return
}

func (cw *Site) PatchContact(contactID int32, xPatches []PatchString) (pContact *Contact, err error) {
	var xBytes []byte
	if xBytes, err = json.Marshal(&xPatches); nil == err {
		pRequest := cw.NewRequest(fmt.Sprintf(`/company/contacts/%d`, contactID), `PATCH`, xBytes)
		if err = pRequest.Do(); nil == err {
			pContact = new(Contact)
			if err = json.Unmarshal(pRequest.Body, pContact); nil != err {
				err = fmt.Errorf(`failed to unmarshal body JSON into Contact struct: %w`, err)
			}
		} else {
			err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
		}
	} else {
		return nil, fmt.Errorf(`failed to marshal patch slice to JSON: %w`, err)
	}

	return
}

func (cw *Site) PatchContactCommunication(contactID, communicationID int32, xPatches []PatchString) (pContactCommunication *ContactCommunication, err error) {
	var xBytes []byte
	if xBytes, err = json.Marshal(&xPatches); nil == err {
		pRequest := cw.NewRequest(fmt.Sprintf(`/company/contacts/%d/communications/%d`, contactID, communicationID), `PATCH`, xBytes)
		if err = pRequest.Do(); nil == err {
			pContactCommunication = new(ContactCommunication)
			if err = json.Unmarshal(pRequest.Body, pContactCommunication); nil != err {
				err = fmt.Errorf(`failed to unmarshal body JSON into ContactCommunication struct: %w`, err)
			}
		} else {
			err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
		}
	} else {
		return nil, fmt.Errorf(`failed to marshal patch slice to JSON: %w`, err)
	}

	return
}

func (cw *Site) PatchContactNote(contactID, moteID int32, xPatches []PatchString) (pContactNote *TContactNote, err error) {
	var xBytes []byte
	if xBytes, err = json.Marshal(&xPatches); nil == err {
		pRequest := cw.NewRequest(fmt.Sprintf(`/company/contacts/%d/notes/%d`, contactID, moteID), `PATCH`, xBytes)
		if err = pRequest.Do(); nil == err {
			pContactNote = new(TContactNote)
			if err = json.Unmarshal(pRequest.Body, pContactNote); nil != err {
				err = fmt.Errorf(`failed to unmarshal body JSON into ContactNote struct: %w`, err)
			}
		} else {
			err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
		}
	} else {
		return nil, fmt.Errorf(`failed to marshal patch slice to JSON: %w`, err)
	}

	return
}

func (cw *Site) DeleteContactCommunication(contactID, communicationItemID int32) (err error) {
	pRequest := cw.NewRequest(fmt.Sprintf(`/company/contacts/%d/communications/%d`, contactID, communicationItemID), `DELETE`, nil)
	if err = pRequest.Do(); nil != err {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}

func (cw *Site) DeleteContactNote(contactID, noteID int32) (err error) {
	pRequest := cw.NewRequest(fmt.Sprintf(`/company/contacts/%d/notes/%d`, contactID, noteID), `DELETE`, nil)
	if err = pRequest.Do(); nil != err {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}

//	for GETing/POSTING preliminary objects referenced by Company, CompanySite, Contact
//\\//	Company init
func (cw *Site) GetCompanyNoteTypesByConditions(conditions string) (xNoteTypes []TCompanyNoteType, err error) {
	pRequest := cw.NewRequest(`/company/noteTypes`, `GET`, nil)
	pRequest.URLValues.Add(`conditions`, conditions)

	if err = pRequest.Do(); nil == err {
//		fmt.Println(string(pRequest.Body))	//	DEBUG

		xNoteTypes = make([]TCompanyNoteType, 0, 1)
		if err = json.Unmarshal(pRequest.Body, &xNoteTypes); nil != err {
			err = fmt.Errorf(`failed to unmarshal body JSON into slice of CompanyNoteType structs: %w`, err)
		}
	} else {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}

func (cw *Site) NewCompanyNoteType(pNoteTypeIn *TCompanyNoteType) (pNoteTypeOut *TCompanyNoteType, err error) {
	var xBytes []byte
	if xBytes, err = json.Marshal(pNoteTypeIn); nil == err {
		pRequest := cw.NewRequest(`/company/noteTypes`, `POST`, xBytes)
		if err = pRequest.Do(); nil == err {
			pNoteTypeOut = new(TCompanyNoteType)
			if err = json.Unmarshal(pRequest.Body, pNoteTypeOut); nil != err {
				err = fmt.Errorf(`failed to unmarshal body JSON into CompanyNoteType struct: %w`, err)
			}
		} else {
			err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
		}
	} else {
		err = fmt.Errorf(`failed to marshal CompanyNoteType struct to JSON: %w`, err)
	}

	return
}

//\\//	Company prelim
func (cw *Site) GetCompanyTypesByConditions(conditions string) (xCompanyTypes []TCompanyType, err error) {
	pRequest := cw.NewRequest(`/company/companies/types`, `GET`, nil)
	pRequest.URLValues.Add(`conditions`, conditions)

	if err = pRequest.Do(); nil == err {
//		fmt.Println(string(pRequest.Body))	//	DEBUG

		xCompanyTypes = make([]TCompanyType, 0, 1)
		if err = json.Unmarshal(pRequest.Body, &xCompanyTypes); nil != err {
			err = fmt.Errorf(`failed to unmarshal body JSON into slice of CompanyType structs: %w`, err)
		}
	} else {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}

func (cw *Site) NewCompanyType(pCompanyTypeIn *TCompanyType) (pCompanyTypeOut *TCompanyType, err error) {
	var xBytes []byte
	if xBytes, err = json.Marshal(pCompanyTypeIn); nil == err {
		pRequest := cw.NewRequest(`/company/companies/types`, `POST`, xBytes)
		if err = pRequest.Do(); nil == err {
			pCompanyTypeOut = new(TCompanyType)
			if err = json.Unmarshal(pRequest.Body, pCompanyTypeOut); nil != err {
				err = fmt.Errorf(`failed to unmarshal body JSON into CompanyType struct: %w`, err)
			}
		} else {
			err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
		}
	} else {
		err = fmt.Errorf(`failed to marshal CompanyType struct to JSON: %w`, err)
	}

	return
}

func (cw *Site) GetMarketDescriptionsByConditions(conditions string) (xMarketDescriptions []TMarketDescription, err error) {
	pRequest := cw.NewRequest(`/company/marketDescriptions`, `GET`, nil)
	pRequest.URLValues.Add(`conditions`, conditions)

	if err = pRequest.Do(); nil == err {
//		fmt.Println(string(pRequest.Body))	//	DEBUG

		xMarketDescriptions = make([]TMarketDescription, 0, 1)
		if err = json.Unmarshal(pRequest.Body, &xMarketDescriptions); nil != err {
			err = fmt.Errorf(`failed to unmarshal body JSON into slice of MarketDescription structs: %w`, err)
		}
	} else {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}

func (cw *Site) NewMarketDescription(pMarketDescriptionIn *TMarketDescription) (pMarketDescriptionOut *TMarketDescription, err error) {
	var xBytes []byte
	if xBytes, err = json.Marshal(pMarketDescriptionIn); nil == err {
		pRequest := cw.NewRequest(`/company/marketDescriptions`, `POST`, xBytes)
		if err = pRequest.Do(); nil == err {
			pMarketDescriptionOut = new(TMarketDescription)
			if err = json.Unmarshal(pRequest.Body, pMarketDescriptionOut); nil != err {
				err = fmt.Errorf(`failed to unmarshal body JSON into MarketDescription struct: %w`, err)
			}
		} else {
			err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
		}
	} else {
		err = fmt.Errorf(`failed to marshal MarketDescription struct to JSON: %w`, err)
	}

	return
}

func (cw *Site) DeleteMarketDescription(id int32) (err error) {
	pRequest := cw.NewRequest(fmt.Sprintf(`/company/marketDescriptions/%d`, id), `DELETE`, nil)
	if err = pRequest.Do(); nil != err {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}

func (cw *Site) GetStatesByConditions(conditions string) (xStates []TState, err error) {
	pRequest := cw.NewRequest(`/company/states`, `GET`, nil)
	pRequest.URLValues.Add(`conditions`, conditions)

	if err = pRequest.Do(); nil == err {
//		fmt.Println(string(pRequest.Body))	//	DEBUG

		xStates = make([]TState, 0, 1)
		if err = json.Unmarshal(pRequest.Body, &xStates); nil != err {
			err = fmt.Errorf(`failed to unmarshal body JSON into slice of State structs: %w`, err)
		}
	} else {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}

func (cw *Site) NewState(pStateIn *TState) (pStateOut *TState, err error) {
	var xBytes []byte
	if xBytes, err = json.Marshal(pStateIn); nil == err {
		pRequest := cw.NewRequest(`/company/states`, `POST`, xBytes)
		if err = pRequest.Do(); nil == err {
			pStateOut = new(TState)
			if err = json.Unmarshal(pRequest.Body, pStateOut); nil != err {
				err = fmt.Errorf(`failed to unmarshal body JSON into State struct: %w`, err)
			}
		} else {
			err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
		}
	} else {
		err = fmt.Errorf(`failed to marshal State struct to JSON: %w`, err)
	}

	return
}

func (cw *Site) GetCountriesByConditions(conditions string) (xCountries []TCountry, err error) {
	pRequest := cw.NewRequest(`/company/countries`, `GET`, nil)
	pRequest.URLValues.Add(`conditions`, conditions)

	if err = pRequest.Do(); nil == err {
//		fmt.Println(string(pRequest.Body))	//	DEBUG

		xCountries = make([]TCountry, 0, 1)
		if err = json.Unmarshal(pRequest.Body, &xCountries); nil != err {
			err = fmt.Errorf(`failed to unmarshal body JSON into slice of Country structs: %w`, err)
		}
	} else {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}

func (cw *Site) NewCountry(pCountryIn *TCountry) (pCountryOut *TCountry, err error) {
	var xBytes []byte
	if xBytes, err = json.Marshal(pCountryIn); nil == err {
		pRequest := cw.NewRequest(`/company/countries`, `POST`, xBytes)
		if err = pRequest.Do(); nil == err {
			pCountryOut = new(TCountry)
			if err = json.Unmarshal(pRequest.Body, pCountryOut); nil != err {
				err = fmt.Errorf(`failed to unmarshal body JSON into Country struct: %w`, err)
			}
		} else {
			err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
		}
	} else {
		err = fmt.Errorf(`failed to marshal Country struct to JSON: %w`, err)
	}

	return
}

func (cw *Site) GetCurrenciesByConditions(conditions string) (xCurrencies []TCurrency, err error) {
	pRequest := cw.NewRequest(`/finance/currencies`, `GET`, nil)
	pRequest.URLValues.Add(`conditions`, conditions)

	if err = pRequest.Do(); nil == err {
//		fmt.Println(string(pRequest.Body))	//	DEBUG

		xCurrencies = make([]TCurrency, 0, 1)
		if err = json.Unmarshal(pRequest.Body, &xCurrencies); nil != err {
			err = fmt.Errorf(`failed to unmarshal body JSON into slice of Currency structs: %w`, err)
		}
	} else {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}

//\\//	Contact init
func (cw *Site) GetCommunicationTypesByConditions(conditions string) (xCommunicationTypes []TCommunicationType, err error) {
	pRequest := cw.NewRequest(`/company/communicationTypes`, `GET`, nil)
	pRequest.URLValues.Add(`conditions`, conditions)

	if err = pRequest.Do(); nil == err {
//		fmt.Println(string(pRequest.Body))	//	DEBUG

		xCommunicationTypes = make([]TCommunicationType, 0, 1)
		if err = json.Unmarshal(pRequest.Body, &xCommunicationTypes); nil != err {
			err = fmt.Errorf(`failed to unmarshal body JSON into slice of CommunicationType structs: %w`, err)
		}
	} else {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}

//\\//	Contact prelim
func (cw *Site) GetContactDepartmentsByConditions(conditions string) (xDepartments []TContactDepartment, err error) {
	pRequest := cw.NewRequest(`/company/contacts/departments`, `GET`, nil)
	pRequest.URLValues.Add(`conditions`, conditions)

	if err = pRequest.Do(); nil == err {
//		fmt.Println(string(pRequest.Body))	//	DEBUG

		xDepartments = make([]TContactDepartment, 0, 1)
		if err = json.Unmarshal(pRequest.Body, &xDepartments); nil != err {
			err = fmt.Errorf(`failed to unmarshal body JSON into slice of ContactDepartment structs: %w`, err)
		}
	} else {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}

func (cw *Site) NewContactDepartment(pDepartmentIn *TContactDepartment) (pDepartmentOut *TContactDepartment, err error) {
	var xBytes []byte
	if xBytes, err = json.Marshal(pDepartmentIn); nil == err {
		pRequest := cw.NewRequest(`/company/contacts/departments`, `POST`, xBytes)
		if err = pRequest.Do(); nil == err {
			pDepartmentOut = new(TContactDepartment)
			if err = json.Unmarshal(pRequest.Body, pDepartmentOut); nil != err {
				err = fmt.Errorf(`failed to unmarshal body JSON into ContactDepartment struct: %w`, err)
			}
		} else {
			err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
		}
	} else {
		err = fmt.Errorf(`failed to marshal ContactDepartment struct to JSON: %w`, err)
	}

	return
}

func (cw *Site) NewContactNote(contactID int32, pNoteIn *TContactNote) (pNoteOut *TContactNote, err error) {
	var xBytes []byte
	if xBytes, err = json.Marshal(pNoteIn); nil == err {
		pRequest := cw.NewRequest(fmt.Sprintf(`/company/contacts/%d/notes`, contactID), `POST`, xBytes)
		if err = pRequest.Do(); nil == err {
			pNoteOut = new(TContactNote)
			if err = json.Unmarshal(pRequest.Body, pNoteOut); nil != err {
				err = fmt.Errorf(`failed to unmarshal body JSON into ContactNote struct: %w`, err)
			}
		} else {
			err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
		}
	} else {
		err = fmt.Errorf(`failed to marshal ContactNote struct to JSON: %w`, err)
	}

	return
}

/*
func (cw *Site) NewContactCommunication(contactID int32, pCCIn *ContactCommunication) (pCCOut *ContactCommunication, err error) {
	var xBytes []byte
	if xBytes, err = json.Marshal(pCCIn); nil == err {
		pRequest := cw.NewRequest(fmt.Sprintf(`/company/contacts/%d/communications`, contactID), `POST`, xBytes)
		if err = pRequest.Do(); nil == err {
			pCCOut = new(ContactCommunication)
			if err = json.Unmarshal(pRequest.Body, pCCOut); nil != err {
				err = fmt.Errorf(`failed to unmarshal body JSON into ContactCommunication struct: %w`, err)
			}
		} else {
			err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
		}
	} else {
		err = fmt.Errorf(`failed to marshal ContactCommunication struct to JSON: %w`, err)
	}

	return
}
*/

func (cw *Site) NewCompanyTypeAssociation(pInput *TCompanyTypeAssociation) (pOutput *TCompanyTypeAssociation, err error) {
	var xBytes []byte
	if xBytes, err = json.Marshal(pInput); nil == err {
//		fmt.Println(string(xBytes))	//	DEBUG

		pRequest := cw.NewRequest(fmt.Sprintf(`/company/companies/%d/typeAssociations`, pInput.Company.ID), `POST`, xBytes)
		if err = pRequest.Do(); nil == err {
			pOutput = new(TCompanyTypeAssociation)
			if err = json.Unmarshal(pRequest.Body, pOutput); nil != err {
				err = fmt.Errorf(`failed to unmarshal body JSON into CompanyTypeAssociation struct: %w`, err)
			}
		} else {
			err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
		}
	} else {
		err = fmt.Errorf(`failed to marshal CompanyTypeAssociation struct to JSON: %w`, err)
	}

	return
}


func (cw *Site) GetContactNotesByContactIDAndConditions(contactID int32, mParams map[string]string) (xNotes []TContactNote, err error) {
	pRequest := cw.NewRequest(fmt.Sprintf(`/company/contacts/%d/notes`, contactID), `GET`, nil)
	for k,v := range mParams {
		pRequest.URLValues.Add(k, v)
	}

	if err = pRequest.Do(); nil == err {
//		fmt.Println(string(pRequest.Body))	//	DEBUG

		xNotes = make([]TContactNote, 0, 1)
		if err = json.Unmarshal(pRequest.Body, &xNotes); nil != err {
			err = fmt.Errorf(`failed to unmarshal body JSON into slice of ContactNote structs: %w`, err)
		}
	} else {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}

func (cw *Site) GetContactNoteByContactAndNoteIDs(contactID, noteID int32) (pNote *TContactNote, err error) {
	pRequest := cw.NewRequest(fmt.Sprintf(`/company/contacts/%d/notes/%d`, contactID, noteID), `GET`, nil)

	if err = pRequest.Do(); nil == err {
//		fmt.Println(string(pRequest.Body))	//	DEBUG

		pNote = new(TContactNote)
		if err = json.Unmarshal(pRequest.Body, pNote); nil != err {
			err = fmt.Errorf(`failed to unmarshal body JSON into ContactNote struct: %w`, err)
		}
	} else {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}


func (cw *Site) GetUserDefinedFieldsByConditions(mParams map[string]string) (xUserDefinedFields []TUserDefinedField, err error) {
	pRequest := cw.NewRequest(`/system/userDefinedFields`, `GET`, nil)
	for k,v := range mParams {
		pRequest.URLValues.Add(k, v)
	}

	if err = pRequest.Do(); nil == err {
//		fmt.Println(string(pRequest.Body))	//	DEBUG

		xUserDefinedFields = make([]TUserDefinedField, 0, 1)
		if err = json.Unmarshal(pRequest.Body, &xUserDefinedFields); nil != err {
			err = fmt.Errorf(`failed to unmarshal body JSON into slice of UserDefinedField structs: %w`, err)
		}
	} else {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}

func (cw *Site) DeleteCompany(companyID int32) (err error) {
	pRequest := cw.NewRequest(fmt.Sprintf(`/company/companies/%d`, companyID), `DELETE`, nil)
	if err = pRequest.Do(); nil != err {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}

func (cw *Site) DeleteCompanySite(companyID, companySiteID int32) (err error) {
	pRequest := cw.NewRequest(fmt.Sprintf(`/company/companies/%d/sites/%d`, companyID, companySiteID), `DELETE`, nil)
	if err = pRequest.Do(); nil != err {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}


//	utility function

func (cw *Site) GetJsonFromEndpoint(endpoint string, mParams map[string]string) (err error) {
	pRequest := cw.NewRequest(endpoint, `GET`, nil)
	for k,v := range mParams {
		pRequest.URLValues.Add(k, v)
	}

	if err = pRequest.Do(); nil == err {
		fmt.Println(string(pRequest.Body))
	} else {
		err = fmt.Errorf(`request failed for %s %s: %w`, pRequest.Method, pRequest.RestAction, err)
	}

	return
}
