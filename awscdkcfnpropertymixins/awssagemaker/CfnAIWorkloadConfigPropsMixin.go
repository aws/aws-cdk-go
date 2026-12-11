package awssagemaker

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssagemaker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::SageMaker::AIWorkloadConfig.
//
// A reusable AI workload configuration that defines datasets, data sources and benchmark tool settings for consistent performance testing of generative AI inference deployments on Amazon SageMaker AI.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnAIWorkloadConfigPropsMixin := awscdkcfnpropertymixins.Aws_sagemaker.NewCfnAIWorkloadConfigPropsMixin(&CfnAIWorkloadConfigMixinProps{
//   	AiWorkloadConfigName: jsii.String("aiWorkloadConfigName"),
//   	AiWorkloadConfigs: &AIWorkloadConfigsProperty{
//   		WorkloadSpec: &WorkloadSpecProperty{
//   			Inline: jsii.String("inline"),
//   		},
//   	},
//   	DatasetConfig: &AIDatasetConfigProperty{
//   		InputDataConfig: &[]interface{}{
//   			&AIWorkloadInputDataConfigProperty{
//   				ChannelName: jsii.String("channelName"),
//   				DataSource: &AIWorkloadDataSourceProperty{
//   					S3DataSource: &AIWorkloadS3DataSourceProperty{
//   						S3Uri: jsii.String("s3Uri"),
//   					},
//   				},
//   			},
//   		},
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-aiworkloadconfig.html
//
type CfnAIWorkloadConfigPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnAIWorkloadConfigMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnAIWorkloadConfigPropsMixin
type jsiiProxy_CfnAIWorkloadConfigPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnAIWorkloadConfigPropsMixin) Props() *CfnAIWorkloadConfigMixinProps {
	var returns *CfnAIWorkloadConfigMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAIWorkloadConfigPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SageMaker::AIWorkloadConfig`.
func NewCfnAIWorkloadConfigPropsMixin(props *CfnAIWorkloadConfigMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnAIWorkloadConfigPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnAIWorkloadConfigPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnAIWorkloadConfigPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnAIWorkloadConfigPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SageMaker::AIWorkloadConfig`.
func NewCfnAIWorkloadConfigPropsMixin_Override(c CfnAIWorkloadConfigPropsMixin, props *CfnAIWorkloadConfigMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnAIWorkloadConfigPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnAIWorkloadConfigPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnAIWorkloadConfigPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnAIWorkloadConfigPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnAIWorkloadConfigPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnAIWorkloadConfigPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnAIWorkloadConfigPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnAIWorkloadConfigPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

