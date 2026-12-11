package awscustomerprofiles

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awscustomerprofiles/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Specifies an Amazon Connect Customer Profiles Domain.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnDomainPropsMixin := awscdkcfnpropertymixins.Aws_customerprofiles.NewCfnDomainPropsMixin(&CfnDomainMixinProps{
//   	DataStore: &DataStoreProperty{
//   		Enabled: jsii.Boolean(false),
//   		Readiness: &ReadinessProperty{
//   			Message: jsii.String("message"),
//   			ProgressPercentage: jsii.Number(123),
//   		},
//   	},
//   	DeadLetterQueueUrl: jsii.String("deadLetterQueueUrl"),
//   	DefaultEncryptionKey: jsii.String("defaultEncryptionKey"),
//   	DefaultExpirationDays: jsii.Number(123),
//   	DomainName: jsii.String("domainName"),
//   	Matching: &MatchingProperty{
//   		AutoMerging: &AutoMergingProperty{
//   			ConflictResolution: &ConflictResolutionProperty{
//   				ConflictResolvingModel: jsii.String("conflictResolvingModel"),
//   				SourceName: jsii.String("sourceName"),
//   			},
//   			Consolidation: &ConsolidationProperty{
//   				MatchingAttributesList: &[]interface{}{
//   					&[]*string{
//   						jsii.String("matchingAttributesList"),
//   					},
//   				},
//   			},
//   			Enabled: jsii.Boolean(false),
//   			MinAllowedConfidenceScoreForMerging: jsii.Number(123),
//   		},
//   		Enabled: jsii.Boolean(false),
//   		ExportingConfig: &ExportingConfigProperty{
//   			S3Exporting: &S3ExportingConfigProperty{
//   				S3BucketName: jsii.String("s3BucketName"),
//   				S3KeyName: jsii.String("s3KeyName"),
//   			},
//   		},
//   		JobSchedule: &JobScheduleProperty{
//   			DayOfTheWeek: jsii.String("dayOfTheWeek"),
//   			Time: jsii.String("time"),
//   		},
//   	},
//   	RuleBasedMatching: &RuleBasedMatchingProperty{
//   		AttributeTypesSelector: &AttributeTypesSelectorProperty{
//   			Address: &[]*string{
//   				jsii.String("address"),
//   			},
//   			AttributeMatchingModel: jsii.String("attributeMatchingModel"),
//   			EmailAddress: &[]*string{
//   				jsii.String("emailAddress"),
//   			},
//   			PhoneNumber: &[]*string{
//   				jsii.String("phoneNumber"),
//   			},
//   		},
//   		ConflictResolution: &ConflictResolutionProperty{
//   			ConflictResolvingModel: jsii.String("conflictResolvingModel"),
//   			SourceName: jsii.String("sourceName"),
//   		},
//   		Enabled: jsii.Boolean(false),
//   		ExportingConfig: &ExportingConfigProperty{
//   			S3Exporting: &S3ExportingConfigProperty{
//   				S3BucketName: jsii.String("s3BucketName"),
//   				S3KeyName: jsii.String("s3KeyName"),
//   			},
//   		},
//   		MatchingRules: &[]interface{}{
//   			&MatchingRuleProperty{
//   				Rule: &[]*string{
//   					jsii.String("rule"),
//   				},
//   			},
//   		},
//   		MaxAllowedRuleLevelForMatching: jsii.Number(123),
//   		MaxAllowedRuleLevelForMerging: jsii.Number(123),
//   		Status: jsii.String("status"),
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-customerprofiles-domain.html
//
type CfnDomainPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnDomainMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnDomainPropsMixin
type jsiiProxy_CfnDomainPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnDomainPropsMixin) Props() *CfnDomainMixinProps {
	var returns *CfnDomainMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnDomainPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::CustomerProfiles::Domain`.
func NewCfnDomainPropsMixin(props *CfnDomainMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnDomainPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnDomainPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnDomainPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_customerprofiles.CfnDomainPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::CustomerProfiles::Domain`.
func NewCfnDomainPropsMixin_Override(c CfnDomainPropsMixin, props *CfnDomainMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_customerprofiles.CfnDomainPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnDomainPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnDomainPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_customerprofiles.CfnDomainPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnDomainPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_customerprofiles.CfnDomainPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnDomainPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnDomainPropsMixin) Supports(construct constructs.IConstruct) *bool {
	if err := c.validateSupportsParameters(construct); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		c,
		"supports",
		[]interface{}{construct},
		&returns,
	)

	return returns
}

