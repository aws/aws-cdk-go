package awscleanrooms

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awscleanrooms/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a membership for a specific collaboration identifier and joins the collaboration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnMembershipPropsMixin := awscdkcfnpropertymixins.Aws_cleanrooms.NewCfnMembershipPropsMixin(&CfnMembershipMixinProps{
//   	CollaborationIdentifier: jsii.String("collaborationIdentifier"),
//   	DefaultJobResultConfiguration: &MembershipProtectedJobResultConfigurationProperty{
//   		OutputConfiguration: &MembershipProtectedJobOutputConfigurationProperty{
//   			S3: &ProtectedJobS3OutputConfigurationInputProperty{
//   				Bucket: jsii.String("bucket"),
//   				KeyPrefix: jsii.String("keyPrefix"),
//   				ResultFormat: jsii.String("resultFormat"),
//   			},
//   		},
//   		RoleArn: jsii.String("roleArn"),
//   	},
//   	DefaultResultConfiguration: &MembershipProtectedQueryResultConfigurationProperty{
//   		OutputConfiguration: &MembershipProtectedQueryOutputConfigurationProperty{
//   			S3: &ProtectedQueryS3OutputConfigurationProperty{
//   				Bucket: jsii.String("bucket"),
//   				KeyPrefix: jsii.String("keyPrefix"),
//   				ResultFormat: jsii.String("resultFormat"),
//   				SingleFileOutput: jsii.Boolean(false),
//   			},
//   		},
//   		RoleArn: jsii.String("roleArn"),
//   	},
//   	IsMetricsEnabled: jsii.Boolean(false),
//   	JobLogStatus: jsii.String("jobLogStatus"),
//   	PaymentConfiguration: &MembershipPaymentConfigurationProperty{
//   		JobCompute: &MembershipJobComputePaymentConfigProperty{
//   			IsResponsible: jsii.Boolean(false),
//   		},
//   		MachineLearning: &MembershipMLPaymentConfigProperty{
//   			ModelInference: &MembershipModelInferencePaymentConfigProperty{
//   				IsResponsible: jsii.Boolean(false),
//   			},
//   			ModelTraining: &MembershipModelTrainingPaymentConfigProperty{
//   				IsResponsible: jsii.Boolean(false),
//   			},
//   			SyntheticDataGeneration: &MembershipSyntheticDataGenerationPaymentConfigProperty{
//   				IsResponsible: jsii.Boolean(false),
//   			},
//   		},
//   		QueryCompute: &MembershipQueryComputePaymentConfigProperty{
//   			IsResponsible: jsii.Boolean(false),
//   		},
//   	},
//   	QueryLogStatus: jsii.String("queryLogStatus"),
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-cleanrooms-membership.html
//
type CfnMembershipPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnMembershipMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnMembershipPropsMixin
type jsiiProxy_CfnMembershipPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnMembershipPropsMixin) Props() *CfnMembershipMixinProps {
	var returns *CfnMembershipMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMembershipPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::CleanRooms::Membership`.
func NewCfnMembershipPropsMixin(props *CfnMembershipMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnMembershipPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnMembershipPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnMembershipPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_cleanrooms.CfnMembershipPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::CleanRooms::Membership`.
func NewCfnMembershipPropsMixin_Override(c CfnMembershipPropsMixin, props *CfnMembershipMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_cleanrooms.CfnMembershipPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnMembershipPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnMembershipPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_cleanrooms.CfnMembershipPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnMembershipPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_cleanrooms.CfnMembershipPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnMembershipPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnMembershipPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

