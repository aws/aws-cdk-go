package awsinvoicing

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsinvoicing/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsinvoicing"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates and manages a procurement portal preference configuration for e-invoice delivery and purchase order retrieval.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnProcurementPortalPreference := awscdk.Aws_invoicing.NewCfnProcurementPortalPreference(this, jsii.String("MyCfnProcurementPortalPreference"), &CfnProcurementPortalPreferenceProps{
//   	BuyerDomain: jsii.String("buyerDomain"),
//   	BuyerIdentifier: jsii.String("buyerIdentifier"),
//   	Contacts: &[]interface{}{
//   		&ContactProperty{
//   			Email: jsii.String("email"),
//   			Name: jsii.String("name"),
//   		},
//   	},
//   	EinvoiceDeliveryEnabled: jsii.Boolean(false),
//   	ProcurementPortalName: jsii.String("procurementPortalName"),
//   	PurchaseOrderRetrievalEnabled: jsii.Boolean(false),
//   	SupplierDomain: jsii.String("supplierDomain"),
//   	SupplierIdentifier: jsii.String("supplierIdentifier"),
//
//   	// the properties below are optional
//   	EinvoiceDeliveryPreference: &EinvoiceDeliveryPreferenceProperty{
//   		ConnectionTestingMethod: jsii.String("connectionTestingMethod"),
//   		EinvoiceDeliveryActivationDate: jsii.String("einvoiceDeliveryActivationDate"),
//   		EinvoiceDeliveryAttachmentTypes: &[]*string{
//   			jsii.String("einvoiceDeliveryAttachmentTypes"),
//   		},
//   		EinvoiceDeliveryDocumentTypes: &[]*string{
//   			jsii.String("einvoiceDeliveryDocumentTypes"),
//   		},
//   		Protocol: jsii.String("protocol"),
//   		PurchaseOrderDataSources: &[]interface{}{
//   			&PurchaseOrderDataSourceProperty{
//   				EinvoiceDeliveryDocumentType: jsii.String("einvoiceDeliveryDocumentType"),
//   				PurchaseOrderDataSourceType: jsii.String("purchaseOrderDataSourceType"),
//   			},
//   		},
//   	},
//   	ProcurementPortalInstanceEndpoint: jsii.String("procurementPortalInstanceEndpoint"),
//   	ProcurementPortalSharedSecret: jsii.String("procurementPortalSharedSecret"),
//   	Selector: &ProcurementPortalPreferenceSelectorProperty{
//   		InvoiceUnitArns: &[]*string{
//   			jsii.String("invoiceUnitArns"),
//   		},
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TestEnvPreference: &TestEnvPreferenceProperty{
//   		BuyerDomain: jsii.String("buyerDomain"),
//   		BuyerIdentifier: jsii.String("buyerIdentifier"),
//   		ProcurementPortalInstanceEndpoint: jsii.String("procurementPortalInstanceEndpoint"),
//   		ProcurementPortalSharedSecret: jsii.String("procurementPortalSharedSecret"),
//   		SupplierDomain: jsii.String("supplierDomain"),
//   		SupplierIdentifier: jsii.String("supplierIdentifier"),
//   	},
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-invoicing-procurementportalpreference.html
//
type CfnProcurementPortalPreference interface {
	awscdk.CfnResource
	awscdk.IInspectable
	interfacesawsinvoicing.IProcurementPortalPreferenceRef
	awscdk.ITaggableV2
	// The AWS account ID associated with this procurement portal preference.
	AttrAwsAccountId() *string
	// The date and time when the procurement portal preference was created.
	AttrCreateDate() *string
	// The current status of the e-invoice delivery preference.
	AttrEinvoiceDeliveryPreferenceStatus() *string
	// The date and time when the procurement portal preference was last updated.
	AttrLastUpdateDate() *string
	// The Amazon Resource Name (ARN) of the procurement portal preference.
	AttrProcurementPortalPreferenceArn() *string
	// The endpoint URL used for retrieving purchase orders from the procurement portal.
	AttrPurchaseOrderRetrievalEndpoint() *string
	// The current status of the purchase order retrieval preference.
	AttrPurchaseOrderRetrievalPreferenceStatus() *string
	// The version number of the procurement portal preference configuration.
	AttrVersion() *float64
	// The domain identifier for the buyer in the procurement portal.
	BuyerDomain() *string
	SetBuyerDomain(val *string)
	// The unique identifier for the buyer in the procurement portal.
	BuyerIdentifier() *string
	SetBuyerIdentifier(val *string)
	// Tag Manager which manages the tags for this resource.
	CdkTagManager() awscdk.TagManager
	// Options for this resource, such as condition, update policy etc.
	CfnOptions() awscdk.ICfnResourceOptions
	CfnProperties() *map[string]interface{}
	CfnPropertyNames() *map[string]*string
	// AWS resource type.
	CfnResourceType() *string
	// List of contact information for portal administrators and technical contacts.
	Contacts() interface{}
	SetContacts(val interface{})
	// Returns: the stack trace of the point where this Resource was created from, sourced
	// from the +metadata+ entry typed +aws:cdk:logicalId+, and with the bottom-most
	// node +internal+ entries filtered.
	CreationStack() *[]*string
	// Indicates whether e-invoice delivery is enabled for this procurement portal preference.
	EinvoiceDeliveryEnabled() interface{}
	SetEinvoiceDeliveryEnabled(val interface{})
	// Specifies the preferences for e-invoice delivery.
	EinvoiceDeliveryPreference() interface{}
	SetEinvoiceDeliveryPreference(val interface{})
	Env() *interfaces.ResourceEnvironment
	// The logical ID for this CloudFormation stack element.
	//
	// The logical ID of the element
	// is calculated from the path of the resource node in the construct tree.
	//
	// To override this value, use `overrideLogicalId(newLogicalId)`.
	//
	// Returns: the logical ID as a stringified token. This value will only get
	// resolved during synthesis.
	LogicalId() *string
	// The tree node.
	Node() constructs.Node
	// The endpoint URL where e-invoices are delivered to the procurement portal.
	ProcurementPortalInstanceEndpoint() *string
	SetProcurementPortalInstanceEndpoint(val *string)
	// The name of the procurement portal.
	ProcurementPortalName() *string
	SetProcurementPortalName(val *string)
	// A reference to a ProcurementPortalPreference resource.
	ProcurementPortalPreferenceRef() *interfacesawsinvoicing.ProcurementPortalPreferenceReference
	// The shared secret or authentication credential used for secure communication with the procurement portal.
	ProcurementPortalSharedSecret() *string
	SetProcurementPortalSharedSecret(val *string)
	// Indicates whether purchase order retrieval is enabled for this procurement portal preference.
	PurchaseOrderRetrievalEnabled() interface{}
	SetPurchaseOrderRetrievalEnabled(val interface{})
	// Return a string that will be resolved to a CloudFormation `{ Ref }` for this element.
	//
	// If, by any chance, the intrinsic reference of a resource is not a string, you could
	// coerce it to an IResolvable through `Lazy.any({ produce: resource.ref })`.
	Ref() *string
	// Specifies criteria for selecting which invoices should be processed.
	Selector() interface{}
	SetSelector(val interface{})
	// The stack in which this element is defined.
	//
	// CfnElements must be defined within a stack scope (directly or indirectly).
	Stack() awscdk.Stack
	// The domain identifier for the supplier in the procurement portal.
	SupplierDomain() *string
	SetSupplierDomain(val *string)
	// The unique identifier for the supplier in the procurement portal.
	SupplierIdentifier() *string
	SetSupplierIdentifier(val *string)
	// The tags associated with this procurement portal preference.
	Tags() *[]*awscdk.CfnTag
	SetTags(val *[]*awscdk.CfnTag)
	// Configuration settings for the test environment of the procurement portal.
	TestEnvPreference() interface{}
	SetTestEnvPreference(val interface{})
	// Deprecated.
	// Deprecated: use `updatedProperties`
	//
	// Return properties modified after initiation
	//
	// Resources that expose mutable properties should override this function to
	// collect and return the properties object for this resource.
	UpdatedProperites() *map[string]interface{}
	// Return properties modified after initiation.
	//
	// Resources that expose mutable properties should override this function to
	// collect and return the properties object for this resource.
	UpdatedProperties() *map[string]interface{}
	// Syntactic sugar for `addOverride(path, undefined)`.
	AddDeletionOverride(path *string)
	// Indicates that this resource depends on another resource and cannot be provisioned unless the other resource has been successfully provisioned.
	//
	// This method has been renamed to `addResourceDependency` to more clearly
	// set it apart from `construct.node.addDependency`. See the documentation
	// of that function for more details.
	// Deprecated: Use `addResourceDependency` instead.
	AddDependency(target awscdk.CfnResource)
	// Indicates that this resource depends on another resource and cannot be provisioned unless the other resource has been successfully provisioned.
	//
	// This can be used for resources across stacks (or nested stack) boundaries
	// and the dependency will automatically be transferred to the relevant scope.
	//
	// This method has been renamed to `addResourceDependency`, which makes it
	// more clear that this method operates at a different level from the
	// construct-level `construct.node.addDependency()` mechanism.
	// Deprecated: Use `addResourceDependency` instead.
	AddDependsOn(target awscdk.CfnResource)
	// Add a value to the CloudFormation Resource Metadata.
	// See: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/metadata-section-structure.html
	//
	// Note that this is a different set of metadata from CDK node metadata; this
	// metadata ends up in the stack template under the resource, whereas CDK
	// node metadata ends up in the Cloud Assembly.
	//
	AddMetadata(key *string, value interface{})
	// Adds an override to the synthesized CloudFormation resource.
	//
	// To add a
	// property override, either use `addPropertyOverride` or prefix `path` with
	// "Properties." (i.e. `Properties.TopicName`).
	//
	// If the override is nested, separate each nested level using a dot (.) in the path parameter.
	// If there is an array as part of the nesting, specify the index in the path.
	//
	// To include a literal `.` in the property name, prefix with a `\`. In most
	// programming languages you will need to write this as `"\\."` because the
	// `\` itself will need to be escaped.
	//
	// For example,
	// ```typescript
	// cfnResource.addOverride('Properties.GlobalSecondaryIndexes.0.Projection.NonKeyAttributes', ['myattribute']);
	// cfnResource.addOverride('Properties.GlobalSecondaryIndexes.1.ProjectionType', 'INCLUDE');
	// ```
	// would add the overrides
	// ```json
	// "Properties": {
	//   "GlobalSecondaryIndexes": [
	//     {
	//       "Projection": {
	//         "NonKeyAttributes": [ "myattribute" ]
	//         ...
	//       }
	//       ...
	//     },
	//     {
	//       "ProjectionType": "INCLUDE"
	//       ...
	//     },
	//   ]
	//   ...
	// }
	// ```
	//
	// The `value` argument to `addOverride` will not be processed or translated
	// in any way. Pass raw JSON values in here with the correct capitalization
	// for CloudFormation. If you pass CDK classes or structs, they will be
	// rendered with lowercased key names, and CloudFormation will reject the
	// template.
	AddOverride(path *string, value interface{})
	// Adds an override that deletes the value of a property from the resource definition.
	AddPropertyDeletionOverride(propertyPath *string)
	// Adds an override to a resource property.
	//
	// Syntactic sugar for `addOverride("Properties.<...>", value)`.
	AddPropertyOverride(propertyPath *string, value interface{})
	// Indicates that this resource depends on another resource and cannot be provisioned unless the other resource has been successfully provisioned.
	//
	// This can be used for resources across stacks (or nested stack) boundaries
	// and the dependency will automatically be transferred to the relevant scope.
	//
	// This method only adds dependencies between L1 resources. If you are
	// looking for a generic construct-to-construct dependency mechanism that works
	// for all constructs including L2s, use `construct.node.addDependency` instead.
	AddResourceDependency(target awscdk.CfnResource, reason *string)
	// Sets the cross-stack reference strength for this resource.
	//
	// When set, any cross-stack reference to this resource will use the specified
	// strength instead of the global default from the consuming stack's context.
	ApplyCrossStackReferenceStrength(strength awscdk.ReferenceStrength)
	// Sets the deletion policy of the resource based on the removal policy specified.
	//
	// The Removal Policy controls what happens to this resource when it stops
	// being managed by CloudFormation, either because you've removed it from the
	// CDK application or because you've made a change that requires the resource
	// to be replaced.
	//
	// The resource can be deleted (`RemovalPolicy.DESTROY`), or left in your AWS
	// account for data recovery and cleanup later (`RemovalPolicy.RETAIN`). In some
	// cases, a snapshot can be taken of the resource prior to deletion
	// (`RemovalPolicy.SNAPSHOT`). A list of resources that support this policy
	// can be found in the following link:.
	// See: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-attribute-deletionpolicy.html#aws-attribute-deletionpolicy-options
	//
	ApplyRemovalPolicy(policy awscdk.RemovalPolicy, options *awscdk.RemovalPolicyOptions)
	CfnPropertyName(cdkPropertyName *string) *string
	// Returns a token for an runtime attribute of this resource.
	//
	// Ideally, use generated attribute accessors (e.g. `resource.arn`), but this can be used for future compatibility
	// in case there is no generated attribute.
	GetAtt(attributeName *string, typeHint awscdk.ResolutionTypeHint) awscdk.Reference
	// Retrieve a value value from the CloudFormation Resource Metadata.
	// See: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/metadata-section-structure.html
	//
	// Note that this is a different set of metadata from CDK node metadata; this
	// metadata ends up in the stack template under the resource, whereas CDK
	// node metadata ends up in the Cloud Assembly.
	//
	GetMetadata(key *string) interface{}
	// Examines the CloudFormation resource and discloses attributes.
	Inspect(inspector awscdk.TreeInspector)
	// Retrieves an array of resources and stacks this resource depends on.
	//
	// For resources depended on directly, returns the `CfnResource` object. For
	// dependencies on other stacks, returns the `Stack` object. The order of the
	// array is not guaranteed.
	ObtainDependencies() *[]interface{}
	// Overrides the auto-generated logical ID with a specific ID.
	OverrideLogicalId(newLogicalId *string)
	// Indicates that this resource no longer depends on another resource.
	//
	// This can be used for resources across stacks (including nested stacks)
	// and the dependency will automatically be removed from the relevant scope.
	// Deprecated: Use `removeResourceDependency` instead.
	RemoveDependency(target awscdk.CfnResource)
	// Indicates that this resource no longer depends on another resource.
	//
	// This can be used for resources across stacks (including nested stacks)
	// and the dependency will automatically be removed from the relevant scope.
	RemoveResourceDependency(target awscdk.CfnResource)
	RenderProperties(props *map[string]interface{}) *map[string]interface{}
	// Replaces one dependency with another.
	ReplaceDependency(target awscdk.CfnResource, newTarget awscdk.CfnResource)
	// Can be overridden by subclasses to determine if this resource will be rendered into the cloudformation template.
	//
	// Returns: `true` if the resource should be included or `false` is the resource
	// should be omitted.
	ShouldSynthesize() *bool
	// Returns a string representation of this construct.
	//
	// Returns: a string representation of this resource.
	ToString() *string
	ValidateProperties(_properties interface{})
	// Applies one or more mixins to this construct.
	//
	// Mixins are applied in order. The list of constructs is captured at the
	// start of the call, so constructs added by a mixin will not be visited.
	// Use multiple `with()` calls if subsequent mixins should apply to added
	// constructs.
	With(mixins ...constructs.IMixin) constructs.IConstruct
}

// The jsii proxy struct for CfnProcurementPortalPreference
type jsiiProxy_CfnProcurementPortalPreference struct {
	internal.Type__awscdkCfnResource
	internal.Type__awscdkIInspectable
	internal.Type__interfacesawsinvoicingIProcurementPortalPreferenceRef
	internal.Type__awscdkITaggableV2
}

func (j *jsiiProxy_CfnProcurementPortalPreference) AttrAwsAccountId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrAwsAccountId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) AttrCreateDate() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrCreateDate",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) AttrEinvoiceDeliveryPreferenceStatus() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrEinvoiceDeliveryPreferenceStatus",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) AttrLastUpdateDate() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrLastUpdateDate",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) AttrProcurementPortalPreferenceArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrProcurementPortalPreferenceArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) AttrPurchaseOrderRetrievalEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrPurchaseOrderRetrievalEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) AttrPurchaseOrderRetrievalPreferenceStatus() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrPurchaseOrderRetrievalPreferenceStatus",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) AttrVersion() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"attrVersion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) BuyerDomain() *string {
	var returns *string
	_jsii_.Get(
		j,
		"buyerDomain",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) BuyerIdentifier() *string {
	var returns *string
	_jsii_.Get(
		j,
		"buyerIdentifier",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) CdkTagManager() awscdk.TagManager {
	var returns awscdk.TagManager
	_jsii_.Get(
		j,
		"cdkTagManager",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) CfnOptions() awscdk.ICfnResourceOptions {
	var returns awscdk.ICfnResourceOptions
	_jsii_.Get(
		j,
		"cfnOptions",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) CfnProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"cfnProperties",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) CfnPropertyNames() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"cfnPropertyNames",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) CfnResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"cfnResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) Contacts() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"contacts",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) EinvoiceDeliveryEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"einvoiceDeliveryEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) EinvoiceDeliveryPreference() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"einvoiceDeliveryPreference",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) LogicalId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logicalId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) ProcurementPortalInstanceEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"procurementPortalInstanceEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) ProcurementPortalName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"procurementPortalName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) ProcurementPortalPreferenceRef() *interfacesawsinvoicing.ProcurementPortalPreferenceReference {
	var returns *interfacesawsinvoicing.ProcurementPortalPreferenceReference
	_jsii_.Get(
		j,
		"procurementPortalPreferenceRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) ProcurementPortalSharedSecret() *string {
	var returns *string
	_jsii_.Get(
		j,
		"procurementPortalSharedSecret",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) PurchaseOrderRetrievalEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"purchaseOrderRetrievalEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) Ref() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ref",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) Selector() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"selector",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) SupplierDomain() *string {
	var returns *string
	_jsii_.Get(
		j,
		"supplierDomain",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) SupplierIdentifier() *string {
	var returns *string
	_jsii_.Get(
		j,
		"supplierIdentifier",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) Tags() *[]*awscdk.CfnTag {
	var returns *[]*awscdk.CfnTag
	_jsii_.Get(
		j,
		"tags",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) TestEnvPreference() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"testEnvPreference",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) UpdatedProperites() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperites",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcurementPortalPreference) UpdatedProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperties",
		&returns,
	)
	return returns
}


// Create a new `AWS::Invoicing::ProcurementPortalPreference`.
func NewCfnProcurementPortalPreference(scope constructs.Construct, id *string, props *CfnProcurementPortalPreferenceProps) CfnProcurementPortalPreference {
	_init_.Initialize()

	if err := validateNewCfnProcurementPortalPreferenceParameters(scope, id, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnProcurementPortalPreference{}

	_jsii_.Create(
		"aws-cdk-lib.aws_invoicing.CfnProcurementPortalPreference",
		[]interface{}{scope, id, props},
		&j,
	)

	return &j
}

// Create a new `AWS::Invoicing::ProcurementPortalPreference`.
func NewCfnProcurementPortalPreference_Override(c CfnProcurementPortalPreference, scope constructs.Construct, id *string, props *CfnProcurementPortalPreferenceProps) {
	_init_.Initialize()

	_jsii_.Create(
		"aws-cdk-lib.aws_invoicing.CfnProcurementPortalPreference",
		[]interface{}{scope, id, props},
		c,
	)
}

func (j *jsiiProxy_CfnProcurementPortalPreference)SetBuyerDomain(val *string) {
	if err := j.validateSetBuyerDomainParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"buyerDomain",
		val,
	)
}

func (j *jsiiProxy_CfnProcurementPortalPreference)SetBuyerIdentifier(val *string) {
	if err := j.validateSetBuyerIdentifierParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"buyerIdentifier",
		val,
	)
}

func (j *jsiiProxy_CfnProcurementPortalPreference)SetContacts(val interface{}) {
	if err := j.validateSetContactsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"contacts",
		val,
	)
}

func (j *jsiiProxy_CfnProcurementPortalPreference)SetEinvoiceDeliveryEnabled(val interface{}) {
	if err := j.validateSetEinvoiceDeliveryEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"einvoiceDeliveryEnabled",
		val,
	)
}

func (j *jsiiProxy_CfnProcurementPortalPreference)SetEinvoiceDeliveryPreference(val interface{}) {
	if err := j.validateSetEinvoiceDeliveryPreferenceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"einvoiceDeliveryPreference",
		val,
	)
}

func (j *jsiiProxy_CfnProcurementPortalPreference)SetProcurementPortalInstanceEndpoint(val *string) {
	_jsii_.Set(
		j,
		"procurementPortalInstanceEndpoint",
		val,
	)
}

func (j *jsiiProxy_CfnProcurementPortalPreference)SetProcurementPortalName(val *string) {
	if err := j.validateSetProcurementPortalNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"procurementPortalName",
		val,
	)
}

func (j *jsiiProxy_CfnProcurementPortalPreference)SetProcurementPortalSharedSecret(val *string) {
	_jsii_.Set(
		j,
		"procurementPortalSharedSecret",
		val,
	)
}

func (j *jsiiProxy_CfnProcurementPortalPreference)SetPurchaseOrderRetrievalEnabled(val interface{}) {
	if err := j.validateSetPurchaseOrderRetrievalEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"purchaseOrderRetrievalEnabled",
		val,
	)
}

func (j *jsiiProxy_CfnProcurementPortalPreference)SetSelector(val interface{}) {
	if err := j.validateSetSelectorParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"selector",
		val,
	)
}

func (j *jsiiProxy_CfnProcurementPortalPreference)SetSupplierDomain(val *string) {
	if err := j.validateSetSupplierDomainParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"supplierDomain",
		val,
	)
}

func (j *jsiiProxy_CfnProcurementPortalPreference)SetSupplierIdentifier(val *string) {
	if err := j.validateSetSupplierIdentifierParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"supplierIdentifier",
		val,
	)
}

func (j *jsiiProxy_CfnProcurementPortalPreference)SetTags(val *[]*awscdk.CfnTag) {
	if err := j.validateSetTagsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tags",
		val,
	)
}

func (j *jsiiProxy_CfnProcurementPortalPreference)SetTestEnvPreference(val interface{}) {
	if err := j.validateSetTestEnvPreferenceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"testEnvPreference",
		val,
	)
}

func CfnProcurementPortalPreference_ArnForProcurementPortalPreference(resource interfacesawsinvoicing.IProcurementPortalPreferenceRef) *string {
	_init_.Initialize()

	if err := validateCfnProcurementPortalPreference_ArnForProcurementPortalPreferenceParameters(resource); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_invoicing.CfnProcurementPortalPreference",
		"arnForProcurementPortalPreference",
		[]interface{}{resource},
		&returns,
	)

	return returns
}

// Returns `true` if a construct is a stack element (i.e. part of the synthesized cloudformation template).
//
// Uses duck-typing instead of `instanceof` to allow stack elements from different
// versions of this library to be included in the same stack.
//
// Returns: The construct as a stack element or undefined if it is not a stack element.
func CfnProcurementPortalPreference_IsCfnElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnProcurementPortalPreference_IsCfnElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_invoicing.CfnProcurementPortalPreference",
		"isCfnElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Checks whether the given object is a CfnProcurementPortalPreference.
func CfnProcurementPortalPreference_IsCfnProcurementPortalPreference(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnProcurementPortalPreference_IsCfnProcurementPortalPreferenceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_invoicing.CfnProcurementPortalPreference",
		"isCfnProcurementPortalPreference",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Check whether the given object is a CfnResource.
func CfnProcurementPortalPreference_IsCfnResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnProcurementPortalPreference_IsCfnResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_invoicing.CfnProcurementPortalPreference",
		"isCfnResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Checks if `x` is a construct.
//
// Use this method instead of `instanceof` to properly detect `Construct`
// instances, even when the construct library is symlinked.
//
// Explanation: in JavaScript, multiple copies of the `constructs` library on
// disk are seen as independent, completely different libraries. As a
// consequence, the class `Construct` in each copy of the `constructs` library
// is seen as a different class, and an instance of one class will not test as
// `instanceof` the other class. `npm install` will not create installations
// like this, but users may manually symlink construct libraries together or
// use a monorepo tool: in those cases, multiple copies of the `constructs`
// library can be accidentally installed, and `instanceof` will behave
// unpredictably. It is safest to avoid using `instanceof`, and using
// this type-testing method instead.
//
// Returns: true if `x` is an object created from a class which extends `Construct`.
func CfnProcurementPortalPreference_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnProcurementPortalPreference_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_invoicing.CfnProcurementPortalPreference",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnProcurementPortalPreference_CFN_RESOURCE_TYPE_NAME() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_invoicing.CfnProcurementPortalPreference",
		"CFN_RESOURCE_TYPE_NAME",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnProcurementPortalPreference) AddDeletionOverride(path *string) {
	if err := c.validateAddDeletionOverrideParameters(path); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDeletionOverride",
		[]interface{}{path},
	)
}

func (c *jsiiProxy_CfnProcurementPortalPreference) AddDependency(target awscdk.CfnResource) {
	if err := c.validateAddDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnProcurementPortalPreference) AddDependsOn(target awscdk.CfnResource) {
	if err := c.validateAddDependsOnParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependsOn",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnProcurementPortalPreference) AddMetadata(key *string, value interface{}) {
	if err := c.validateAddMetadataParameters(key, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addMetadata",
		[]interface{}{key, value},
	)
}

func (c *jsiiProxy_CfnProcurementPortalPreference) AddOverride(path *string, value interface{}) {
	if err := c.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (c *jsiiProxy_CfnProcurementPortalPreference) AddPropertyDeletionOverride(propertyPath *string) {
	if err := c.validateAddPropertyDeletionOverrideParameters(propertyPath); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyDeletionOverride",
		[]interface{}{propertyPath},
	)
}

func (c *jsiiProxy_CfnProcurementPortalPreference) AddPropertyOverride(propertyPath *string, value interface{}) {
	if err := c.validateAddPropertyOverrideParameters(propertyPath, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyOverride",
		[]interface{}{propertyPath, value},
	)
}

func (c *jsiiProxy_CfnProcurementPortalPreference) AddResourceDependency(target awscdk.CfnResource, reason *string) {
	if err := c.validateAddResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addResourceDependency",
		[]interface{}{target, reason},
	)
}

func (c *jsiiProxy_CfnProcurementPortalPreference) ApplyCrossStackReferenceStrength(strength awscdk.ReferenceStrength) {
	if err := c.validateApplyCrossStackReferenceStrengthParameters(strength); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyCrossStackReferenceStrength",
		[]interface{}{strength},
	)
}

func (c *jsiiProxy_CfnProcurementPortalPreference) ApplyRemovalPolicy(policy awscdk.RemovalPolicy, options *awscdk.RemovalPolicyOptions) {
	if err := c.validateApplyRemovalPolicyParameters(options); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyRemovalPolicy",
		[]interface{}{policy, options},
	)
}

func (c *jsiiProxy_CfnProcurementPortalPreference) CfnPropertyName(cdkPropertyName *string) *string {
	if err := c.validateCfnPropertyNameParameters(cdkPropertyName); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		c,
		"cfnPropertyName",
		[]interface{}{cdkPropertyName},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnProcurementPortalPreference) GetAtt(attributeName *string, typeHint awscdk.ResolutionTypeHint) awscdk.Reference {
	if err := c.validateGetAttParameters(attributeName); err != nil {
		panic(err)
	}
	var returns awscdk.Reference

	_jsii_.Invoke(
		c,
		"getAtt",
		[]interface{}{attributeName, typeHint},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnProcurementPortalPreference) GetMetadata(key *string) interface{} {
	if err := c.validateGetMetadataParameters(key); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		c,
		"getMetadata",
		[]interface{}{key},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnProcurementPortalPreference) Inspect(inspector awscdk.TreeInspector) {
	if err := c.validateInspectParameters(inspector); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"inspect",
		[]interface{}{inspector},
	)
}

func (c *jsiiProxy_CfnProcurementPortalPreference) ObtainDependencies() *[]interface{} {
	var returns *[]interface{}

	_jsii_.Invoke(
		c,
		"obtainDependencies",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnProcurementPortalPreference) OverrideLogicalId(newLogicalId *string) {
	if err := c.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (c *jsiiProxy_CfnProcurementPortalPreference) RemoveDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnProcurementPortalPreference) RemoveResourceDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeResourceDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnProcurementPortalPreference) RenderProperties(props *map[string]interface{}) *map[string]interface{} {
	if err := c.validateRenderPropertiesParameters(props); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		c,
		"renderProperties",
		[]interface{}{props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnProcurementPortalPreference) ReplaceDependency(target awscdk.CfnResource, newTarget awscdk.CfnResource) {
	if err := c.validateReplaceDependencyParameters(target, newTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"replaceDependency",
		[]interface{}{target, newTarget},
	)
}

func (c *jsiiProxy_CfnProcurementPortalPreference) ShouldSynthesize() *bool {
	var returns *bool

	_jsii_.Invoke(
		c,
		"shouldSynthesize",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnProcurementPortalPreference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnProcurementPortalPreference) ValidateProperties(_properties interface{}) {
	if err := c.validateValidatePropertiesParameters(_properties); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"validateProperties",
		[]interface{}{_properties},
	)
}

func (c *jsiiProxy_CfnProcurementPortalPreference) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		c,
		"with",
		args,
		&returns,
	)

	return returns
}

