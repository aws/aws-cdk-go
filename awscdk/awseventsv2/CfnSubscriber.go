package awseventsv2

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awseventsv2/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawseventsv2"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource type definition for AWS::EventsV2::Subscriber, an Amazon EventBridge subscription that delivers events from an event bus to a target.
//
// Canonical identity is the combination of bus, name, and target. Replacement uses delete_then_create.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnSubscriber := awscdk.Aws_eventsv2.NewCfnSubscriber(this, jsii.String("MyCfnSubscriber"), &CfnSubscriberProps{
//   	EventBusArn: jsii.String("eventBusArn"),
//   	InvokeConfiguration: &InvokeConfigurationProperty{
//   		RoleArn: jsii.String("roleArn"),
//   		TargetArn: jsii.String("targetArn"),
//
//   		// the properties below are optional
//   		EventBusV2Parameters: &EventBusV2ParametersProperty{
//   			DeduplicationConfiguration: &DeduplicationConfigurationProperty{
//   				DeduplicationType: jsii.String("deduplicationType"),
//   			},
//   			Metadata: map[string]*string{
//   				"metadataKey": jsii.String("metadata"),
//   			},
//   			SystemMetadata: &EventBusV2SystemMetadataProperty{
//   				DeduplicationId: jsii.String("deduplicationId"),
//   				EventGroupId: jsii.String("eventGroupId"),
//   			},
//   		},
//   		HttpParameters: &HttpParametersProperty{
//   			HeaderParameters: map[string]*string{
//   				"headerParametersKey": jsii.String("headerParameters"),
//   			},
//   			InvocationTimeoutSeconds: jsii.String("invocationTimeoutSeconds"),
//   			PathParameterValues: &[]*string{
//   				jsii.String("pathParameterValues"),
//   			},
//   			QueryStringParameters: map[string]*string{
//   				"queryStringParametersKey": jsii.String("queryStringParameters"),
//   			},
//   		},
//   		KinesisParameters: &KinesisParametersProperty{
//   			ExplicitHashKey: jsii.String("explicitHashKey"),
//   			PartitionKey: jsii.String("partitionKey"),
//   		},
//   		LambdaParameters: &LambdaParametersProperty{
//   			DurableExecutionName: jsii.String("durableExecutionName"),
//   			InvocationTimeoutSeconds: jsii.String("invocationTimeoutSeconds"),
//   			InvocationType: jsii.String("invocationType"),
//   			Qualifier: jsii.String("qualifier"),
//   			TenantId: jsii.String("tenantId"),
//   		},
//   		MskParameters: &MskParametersProperty{
//   			Connectivity: jsii.String("connectivity"),
//   			TopicName: jsii.String("topicName"),
//
//   			// the properties below are optional
//   			Acks: jsii.String("acks"),
//   			ClientId: jsii.String("clientId"),
//   			Compression: jsii.String("compression"),
//   			Headers: &[]interface{}{
//   				&MskHeaderProperty{
//   					Key: jsii.String("key"),
//
//   					// the properties below are optional
//   					Value: jsii.String("value"),
//   				},
//   			},
//   			PartitionKey: jsii.String("partitionKey"),
//   		},
//   		SnsParameters: &SnsParametersProperty{
//   			MessageAttributes: map[string]interface{}{
//   				"messageAttributesKey": &MessageAttributeValueProperty{
//   					DataType: jsii.String("dataType"),
//
//   					// the properties below are optional
//   					BinaryValue: jsii.String("binaryValue"),
//   					StringValue: jsii.String("stringValue"),
//   				},
//   			},
//   			MessageDeduplicationId: jsii.String("messageDeduplicationId"),
//   			MessageGroupId: jsii.String("messageGroupId"),
//   			MessageStructure: jsii.String("messageStructure"),
//   			Subject: jsii.String("subject"),
//   		},
//   		SqsParameters: &SqsParametersProperty{
//   			DelaySeconds: jsii.String("delaySeconds"),
//   			MessageAttributes: map[string]interface{}{
//   				"messageAttributesKey": &MessageAttributeValueProperty{
//   					DataType: jsii.String("dataType"),
//
//   					// the properties below are optional
//   					BinaryValue: jsii.String("binaryValue"),
//   					StringValue: jsii.String("stringValue"),
//   				},
//   			},
//   			MessageDeduplicationId: jsii.String("messageDeduplicationId"),
//   			MessageGroupId: jsii.String("messageGroupId"),
//   			MessageSystemAttributes: map[string]interface{}{
//   				"messageSystemAttributesKey": &MessageAttributeValueProperty{
//   					DataType: jsii.String("dataType"),
//
//   					// the properties below are optional
//   					BinaryValue: jsii.String("binaryValue"),
//   					StringValue: jsii.String("stringValue"),
//   				},
//   			},
//   		},
//   		StepFunctionsParameters: &StepFunctionsParametersProperty{
//   			InvocationTimeoutSeconds: jsii.String("invocationTimeoutSeconds"),
//   			InvocationType: jsii.String("invocationType"),
//   			Name: jsii.String("name"),
//   			TraceHeader: jsii.String("traceHeader"),
//   		},
//   		UniversalTargetParameters: &UniversalTargetParametersProperty{
//   			Input: jsii.String("input"),
//
//   			// the properties below are optional
//   			InvocationTimeoutSeconds: jsii.String("invocationTimeoutSeconds"),
//   		},
//   	},
//   	Name: jsii.String("name"),
//
//   	// the properties below are optional
//   	BatchConfiguration: &BatchConfigurationProperty{
//   		MaxBatchSize: jsii.Number(123),
//   		MaxBatchWindowInSeconds: jsii.Number(123),
//   	},
//   	Description: jsii.String("description"),
//   	FilterConfiguration: &FilterConfigurationProperty{
//   		Filters: &[]interface{}{
//   			&FilterProperty{
//   				Pattern: jsii.String("pattern"),
//   				Scope: jsii.String("scope"),
//   			},
//   		},
//
//   		// the properties below are optional
//   		Language: jsii.String("language"),
//   	},
//   	LogConfiguration: &LogConfigurationProperty{
//   		IncludePayload: jsii.String("includePayload"),
//   		Level: jsii.String("level"),
//   	},
//   	OnFailureConfiguration: &OnFailureConfigurationProperty{
//   		Arn: jsii.String("arn"),
//   	},
//   	PointInTimeConfiguration: &PointInTimeConfigurationProperty{
//   		PointType: jsii.String("pointType"),
//
//   		// the properties below are optional
//   		EndPoint: jsii.Number(123),
//   		StartingPoint: jsii.Number(123),
//   	},
//   	ResumePosition: jsii.String("resumePosition"),
//   	RetryPolicy: &RetryPolicyProperty{
//   		MaxEventAgeInSeconds: jsii.Number(123),
//   		MaxRetryAttempts: jsii.Number(123),
//   		RetryStrategy: jsii.String("retryStrategy"),
//   	},
//   	StartingPosition: jsii.String("startingPosition"),
//   	State: jsii.String("state"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	Transformer: &TransformerProperty{
//   		JsonataConfiguration: &JsonataConfigurationProperty{
//   			Expression: jsii.String("expression"),
//   		},
//   		Type: jsii.String("type"),
//   	},
//   	Type: jsii.String("type"),
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-eventsv2-subscriber.html
//
type CfnSubscriber interface {
	awscdk.CfnResource
	awscdk.IInspectable
	interfacesawseventsv2.ISubscriberRef
	awscdk.ITaggableV2
	// The name of the event bus this subscriber belongs to.
	//
	// This property is read-only.
	AttrBusName() *string
	// Creation timestamp (ISO-8601), read-only.
	AttrCreationTime() *string
	// Last-modification timestamp (ISO-8601), read-only.
	AttrLastModifiedTime() *string
	// The Amazon Resource Name (ARN) of the subscriber.
	AttrSubscriberArn() *string
	// Configuration for batching events into a single delivery.
	BatchConfiguration() interface{}
	SetBatchConfiguration(val interface{})
	// Tag Manager which manages the tags for this resource.
	CdkTagManager() awscdk.TagManager
	// Options for this resource, such as condition, update policy etc.
	CfnOptions() awscdk.ICfnResourceOptions
	CfnProperties() *map[string]interface{}
	CfnPropertyNames() *map[string]*string
	// AWS resource type.
	CfnResourceType() *string
	// Returns: the stack trace of the point where this Resource was created from, sourced
	// from the +metadata+ entry typed +aws:cdk:logicalId+, and with the bottom-most
	// node +internal+ entries filtered.
	CreationStack() *[]*string
	// A description of the subscriber.
	Description() *string
	SetDescription(val *string)
	Env() *interfaces.ResourceEnvironment
	// The ARN of the event bus this subscriber belongs to.
	EventBusArn() *string
	SetEventBusArn(val *string)
	// Configuration for filtering which events are delivered to the target.
	FilterConfiguration() interface{}
	SetFilterConfiguration(val interface{})
	// Configuration for how the subscriber invokes its target.
	InvokeConfiguration() interface{}
	SetInvokeConfiguration(val interface{})
	// Delivery logging configuration.
	LogConfiguration() interface{}
	SetLogConfiguration(val interface{})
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
	// The name of the subscriber.
	Name() *string
	SetName(val *string)
	// The tree node.
	Node() constructs.Node
	// The destination for events that could not be delivered.
	OnFailureConfiguration() interface{}
	SetOnFailureConfiguration(val interface{})
	// The point in time to start delivering events from, used when StartingPosition is POINT_IN_TIME.
	PointInTimeConfiguration() interface{}
	SetPointInTimeConfiguration(val interface{})
	// Return a string that will be resolved to a CloudFormation `{ Ref }` for this element.
	//
	// If, by any chance, the intrinsic reference of a resource is not a string, you could
	// coerce it to an IResolvable through `Lazy.any({ produce: resource.ref })`.
	Ref() *string
	// Resume-time control, never returned by the service.
	ResumePosition() *string
	SetResumePosition(val *string)
	// The retry policy for failed deliveries.
	RetryPolicy() interface{}
	SetRetryPolicy(val interface{})
	// The stack in which this element is defined.
	//
	// CfnElements must be defined within a stack scope (directly or indirectly).
	Stack() awscdk.Stack
	// Where the subscriber starts reading events: LATEST starts from the newest events;.
	StartingPosition() *string
	SetStartingPosition(val *string)
	// The run state of the subscriber.
	State() *string
	SetState(val *string)
	// A reference to a Subscriber resource.
	SubscriberRef() *interfacesawseventsv2.SubscriberReference
	// The tags assigned to the subscriber.
	Tags() *[]*awscdk.CfnTag
	SetTags(val *[]*awscdk.CfnTag)
	// Configuration for transforming events before delivery: the raw payload, the payload with its metadata envelope, or the output of a JSONata expression.
	Transformer() interface{}
	SetTransformer(val interface{})
	// The delivery ordering mode of the subscriber.
	Type() *string
	SetType(val *string)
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

// The jsii proxy struct for CfnSubscriber
type jsiiProxy_CfnSubscriber struct {
	internal.Type__awscdkCfnResource
	internal.Type__awscdkIInspectable
	internal.Type__interfacesawseventsv2ISubscriberRef
	internal.Type__awscdkITaggableV2
}

func (j *jsiiProxy_CfnSubscriber) AttrBusName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrBusName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) AttrCreationTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrCreationTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) AttrLastModifiedTime() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrLastModifiedTime",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) AttrSubscriberArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrSubscriberArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) BatchConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"batchConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) CdkTagManager() awscdk.TagManager {
	var returns awscdk.TagManager
	_jsii_.Get(
		j,
		"cdkTagManager",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) CfnOptions() awscdk.ICfnResourceOptions {
	var returns awscdk.ICfnResourceOptions
	_jsii_.Get(
		j,
		"cfnOptions",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) CfnProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"cfnProperties",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) CfnPropertyNames() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"cfnPropertyNames",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) CfnResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"cfnResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) Description() *string {
	var returns *string
	_jsii_.Get(
		j,
		"description",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) EventBusArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"eventBusArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) FilterConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"filterConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) InvokeConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"invokeConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) LogConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"logConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) LogicalId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logicalId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) Name() *string {
	var returns *string
	_jsii_.Get(
		j,
		"name",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) OnFailureConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"onFailureConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) PointInTimeConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"pointInTimeConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) Ref() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ref",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) ResumePosition() *string {
	var returns *string
	_jsii_.Get(
		j,
		"resumePosition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) RetryPolicy() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"retryPolicy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) StartingPosition() *string {
	var returns *string
	_jsii_.Get(
		j,
		"startingPosition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) State() *string {
	var returns *string
	_jsii_.Get(
		j,
		"state",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) SubscriberRef() *interfacesawseventsv2.SubscriberReference {
	var returns *interfacesawseventsv2.SubscriberReference
	_jsii_.Get(
		j,
		"subscriberRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) Tags() *[]*awscdk.CfnTag {
	var returns *[]*awscdk.CfnTag
	_jsii_.Get(
		j,
		"tags",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) Transformer() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"transformer",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) Type() *string {
	var returns *string
	_jsii_.Get(
		j,
		"type",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) UpdatedProperites() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperites",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriber) UpdatedProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperties",
		&returns,
	)
	return returns
}


// Create a new `AWS::EventsV2::Subscriber`.
func NewCfnSubscriber(scope constructs.Construct, id *string, props *CfnSubscriberProps) CfnSubscriber {
	_init_.Initialize()

	if err := validateNewCfnSubscriberParameters(scope, id, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnSubscriber{}

	_jsii_.Create(
		"aws-cdk-lib.aws_eventsv2.CfnSubscriber",
		[]interface{}{scope, id, props},
		&j,
	)

	return &j
}

// Create a new `AWS::EventsV2::Subscriber`.
func NewCfnSubscriber_Override(c CfnSubscriber, scope constructs.Construct, id *string, props *CfnSubscriberProps) {
	_init_.Initialize()

	_jsii_.Create(
		"aws-cdk-lib.aws_eventsv2.CfnSubscriber",
		[]interface{}{scope, id, props},
		c,
	)
}

func (j *jsiiProxy_CfnSubscriber)SetBatchConfiguration(val interface{}) {
	if err := j.validateSetBatchConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"batchConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnSubscriber)SetDescription(val *string) {
	_jsii_.Set(
		j,
		"description",
		val,
	)
}

func (j *jsiiProxy_CfnSubscriber)SetEventBusArn(val *string) {
	if err := j.validateSetEventBusArnParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"eventBusArn",
		val,
	)
}

func (j *jsiiProxy_CfnSubscriber)SetFilterConfiguration(val interface{}) {
	if err := j.validateSetFilterConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"filterConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnSubscriber)SetInvokeConfiguration(val interface{}) {
	if err := j.validateSetInvokeConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"invokeConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnSubscriber)SetLogConfiguration(val interface{}) {
	if err := j.validateSetLogConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"logConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnSubscriber)SetName(val *string) {
	if err := j.validateSetNameParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"name",
		val,
	)
}

func (j *jsiiProxy_CfnSubscriber)SetOnFailureConfiguration(val interface{}) {
	if err := j.validateSetOnFailureConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"onFailureConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnSubscriber)SetPointInTimeConfiguration(val interface{}) {
	if err := j.validateSetPointInTimeConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"pointInTimeConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnSubscriber)SetResumePosition(val *string) {
	_jsii_.Set(
		j,
		"resumePosition",
		val,
	)
}

func (j *jsiiProxy_CfnSubscriber)SetRetryPolicy(val interface{}) {
	if err := j.validateSetRetryPolicyParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"retryPolicy",
		val,
	)
}

func (j *jsiiProxy_CfnSubscriber)SetStartingPosition(val *string) {
	_jsii_.Set(
		j,
		"startingPosition",
		val,
	)
}

func (j *jsiiProxy_CfnSubscriber)SetState(val *string) {
	_jsii_.Set(
		j,
		"state",
		val,
	)
}

func (j *jsiiProxy_CfnSubscriber)SetTags(val *[]*awscdk.CfnTag) {
	if err := j.validateSetTagsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tags",
		val,
	)
}

func (j *jsiiProxy_CfnSubscriber)SetTransformer(val interface{}) {
	if err := j.validateSetTransformerParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"transformer",
		val,
	)
}

func (j *jsiiProxy_CfnSubscriber)SetType(val *string) {
	_jsii_.Set(
		j,
		"type",
		val,
	)
}

func CfnSubscriber_ArnForSubscriber(resource interfacesawseventsv2.ISubscriberRef) *string {
	_init_.Initialize()

	if err := validateCfnSubscriber_ArnForSubscriberParameters(resource); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_eventsv2.CfnSubscriber",
		"arnForSubscriber",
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
func CfnSubscriber_IsCfnElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnSubscriber_IsCfnElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_eventsv2.CfnSubscriber",
		"isCfnElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Check whether the given object is a CfnResource.
func CfnSubscriber_IsCfnResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnSubscriber_IsCfnResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_eventsv2.CfnSubscriber",
		"isCfnResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Checks whether the given object is a CfnSubscriber.
func CfnSubscriber_IsCfnSubscriber(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnSubscriber_IsCfnSubscriberParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_eventsv2.CfnSubscriber",
		"isCfnSubscriber",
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
func CfnSubscriber_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnSubscriber_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_eventsv2.CfnSubscriber",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnSubscriber_CFN_RESOURCE_TYPE_NAME() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_eventsv2.CfnSubscriber",
		"CFN_RESOURCE_TYPE_NAME",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnSubscriber) AddDeletionOverride(path *string) {
	if err := c.validateAddDeletionOverrideParameters(path); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDeletionOverride",
		[]interface{}{path},
	)
}

func (c *jsiiProxy_CfnSubscriber) AddDependency(target awscdk.CfnResource) {
	if err := c.validateAddDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnSubscriber) AddDependsOn(target awscdk.CfnResource) {
	if err := c.validateAddDependsOnParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependsOn",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnSubscriber) AddMetadata(key *string, value interface{}) {
	if err := c.validateAddMetadataParameters(key, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addMetadata",
		[]interface{}{key, value},
	)
}

func (c *jsiiProxy_CfnSubscriber) AddOverride(path *string, value interface{}) {
	if err := c.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (c *jsiiProxy_CfnSubscriber) AddPropertyDeletionOverride(propertyPath *string) {
	if err := c.validateAddPropertyDeletionOverrideParameters(propertyPath); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyDeletionOverride",
		[]interface{}{propertyPath},
	)
}

func (c *jsiiProxy_CfnSubscriber) AddPropertyOverride(propertyPath *string, value interface{}) {
	if err := c.validateAddPropertyOverrideParameters(propertyPath, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyOverride",
		[]interface{}{propertyPath, value},
	)
}

func (c *jsiiProxy_CfnSubscriber) AddResourceDependency(target awscdk.CfnResource, reason *string) {
	if err := c.validateAddResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addResourceDependency",
		[]interface{}{target, reason},
	)
}

func (c *jsiiProxy_CfnSubscriber) ApplyCrossStackReferenceStrength(strength awscdk.ReferenceStrength) {
	if err := c.validateApplyCrossStackReferenceStrengthParameters(strength); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyCrossStackReferenceStrength",
		[]interface{}{strength},
	)
}

func (c *jsiiProxy_CfnSubscriber) ApplyRemovalPolicy(policy awscdk.RemovalPolicy, options *awscdk.RemovalPolicyOptions) {
	if err := c.validateApplyRemovalPolicyParameters(options); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyRemovalPolicy",
		[]interface{}{policy, options},
	)
}

func (c *jsiiProxy_CfnSubscriber) CfnPropertyName(cdkPropertyName *string) *string {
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

func (c *jsiiProxy_CfnSubscriber) GetAtt(attributeName *string, typeHint awscdk.ResolutionTypeHint) awscdk.Reference {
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

func (c *jsiiProxy_CfnSubscriber) GetMetadata(key *string) interface{} {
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

func (c *jsiiProxy_CfnSubscriber) Inspect(inspector awscdk.TreeInspector) {
	if err := c.validateInspectParameters(inspector); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"inspect",
		[]interface{}{inspector},
	)
}

func (c *jsiiProxy_CfnSubscriber) ObtainDependencies() *[]interface{} {
	var returns *[]interface{}

	_jsii_.Invoke(
		c,
		"obtainDependencies",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnSubscriber) OverrideLogicalId(newLogicalId *string) {
	if err := c.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (c *jsiiProxy_CfnSubscriber) RemoveDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnSubscriber) RemoveResourceDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeResourceDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnSubscriber) RenderProperties(props *map[string]interface{}) *map[string]interface{} {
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

func (c *jsiiProxy_CfnSubscriber) ReplaceDependency(target awscdk.CfnResource, newTarget awscdk.CfnResource) {
	if err := c.validateReplaceDependencyParameters(target, newTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"replaceDependency",
		[]interface{}{target, newTarget},
	)
}

func (c *jsiiProxy_CfnSubscriber) ShouldSynthesize() *bool {
	var returns *bool

	_jsii_.Invoke(
		c,
		"shouldSynthesize",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnSubscriber) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnSubscriber) ValidateProperties(_properties interface{}) {
	if err := c.validateValidatePropertiesParameters(_properties); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"validateProperties",
		[]interface{}{_properties},
	)
}

func (c *jsiiProxy_CfnSubscriber) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

