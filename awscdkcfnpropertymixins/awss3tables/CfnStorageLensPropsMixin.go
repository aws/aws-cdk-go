package awss3tables

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awss3tables/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::S3Tables::StorageLens.
//
// Creates an S3 Storage Lens configuration for table buckets.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnStorageLensPropsMixin := awscdkcfnpropertymixins.Aws_s3tables.NewCfnStorageLensPropsMixin(&CfnStorageLensMixinProps{
//   	AdvancedMetricsCategories: &[]*string{
//   		jsii.String("advancedMetricsCategories"),
//   	},
//   	AwsOrg: &AwsOrgProperty{
//   		Arn: jsii.String("arn"),
//   	},
//   	DataExport: &DataExportProperty{
//   		CloudWatchMetrics: &CloudWatchMetricsProperty{
//   			IsEnabled: jsii.Boolean(false),
//   		},
//   		S3BucketDestination: &S3BucketDestinationProperty{
//   			AccountId: jsii.String("accountId"),
//   			Arn: jsii.String("arn"),
//   			Encryption: &EncryptionConfigurationProperty{
//   				KmsKeyArn: jsii.String("kmsKeyArn"),
//   				SseAlgorithm: jsii.String("sseAlgorithm"),
//   			},
//   			Format: jsii.String("format"),
//   			OutputSchemaVersion: jsii.String("outputSchemaVersion"),
//   			Prefix: jsii.String("prefix"),
//   		},
//   		StorageLensTableDestination: &StorageLensTableDestinationProperty{
//   			Encryption: &EncryptionConfigurationProperty{
//   				KmsKeyArn: jsii.String("kmsKeyArn"),
//   				SseAlgorithm: jsii.String("sseAlgorithm"),
//   			},
//   			IsEnabled: jsii.Boolean(false),
//   		},
//   	},
//   	Exclude: &StorageLensScopeProperty{
//   		Regions: &[]*string{
//   			jsii.String("regions"),
//   		},
//   		TableBuckets: &[]*string{
//   			jsii.String("tableBuckets"),
//   		},
//   	},
//   	Include: &StorageLensScopeProperty{
//   		Regions: &[]*string{
//   			jsii.String("regions"),
//   		},
//   		TableBuckets: &[]*string{
//   			jsii.String("tableBuckets"),
//   		},
//   	},
//   	IsEnabled: jsii.Boolean(false),
//   	StorageLensConfigurationId: jsii.String("storageLensConfigurationId"),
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3tables-storagelens.html
//
type CfnStorageLensPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnStorageLensMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnStorageLensPropsMixin
type jsiiProxy_CfnStorageLensPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnStorageLensPropsMixin) Props() *CfnStorageLensMixinProps {
	var returns *CfnStorageLensMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnStorageLensPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::S3Tables::StorageLens`.
func NewCfnStorageLensPropsMixin(props *CfnStorageLensMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnStorageLensPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnStorageLensPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnStorageLensPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnStorageLensPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::S3Tables::StorageLens`.
func NewCfnStorageLensPropsMixin_Override(c CfnStorageLensPropsMixin, props *CfnStorageLensMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnStorageLensPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnStorageLensPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnStorageLensPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnStorageLensPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnStorageLensPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_s3tables.CfnStorageLensPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnStorageLensPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnStorageLensPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

