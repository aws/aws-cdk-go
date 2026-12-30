package awss3

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awss3/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The AWS::S3::StorageLens resource creates an Amazon S3 Storage Lens configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//   var sses3 interface{}
//
//   cfnStorageLensPropsMixin := awscdkcfnpropertymixins.Aws_s3.NewCfnStorageLensPropsMixin(&CfnStorageLensMixinProps{
//   	StorageLensConfiguration: &StorageLensConfigurationProperty{
//   		AccountLevel: &AccountLevelProperty{
//   			ActivityMetrics: &ActivityMetricsProperty{
//   				IsEnabled: jsii.Boolean(false),
//   			},
//   			AdvancedCostOptimizationMetrics: &AdvancedCostOptimizationMetricsProperty{
//   				IsEnabled: jsii.Boolean(false),
//   			},
//   			AdvancedDataProtectionMetrics: &AdvancedDataProtectionMetricsProperty{
//   				IsEnabled: jsii.Boolean(false),
//   			},
//   			AdvancedPerformanceMetrics: &AdvancedPerformanceMetricsProperty{
//   				IsEnabled: jsii.Boolean(false),
//   			},
//   			BucketLevel: &BucketLevelProperty{
//   				ActivityMetrics: &ActivityMetricsProperty{
//   					IsEnabled: jsii.Boolean(false),
//   				},
//   				AdvancedCostOptimizationMetrics: &AdvancedCostOptimizationMetricsProperty{
//   					IsEnabled: jsii.Boolean(false),
//   				},
//   				AdvancedDataProtectionMetrics: &AdvancedDataProtectionMetricsProperty{
//   					IsEnabled: jsii.Boolean(false),
//   				},
//   				AdvancedPerformanceMetrics: &AdvancedPerformanceMetricsProperty{
//   					IsEnabled: jsii.Boolean(false),
//   				},
//   				DetailedStatusCodesMetrics: &DetailedStatusCodesMetricsProperty{
//   					IsEnabled: jsii.Boolean(false),
//   				},
//   				PrefixLevel: &PrefixLevelProperty{
//   					StorageMetrics: &PrefixLevelStorageMetricsProperty{
//   						IsEnabled: jsii.Boolean(false),
//   						SelectionCriteria: &SelectionCriteriaProperty{
//   							Delimiter: jsii.String("delimiter"),
//   							MaxDepth: jsii.Number(123),
//   							MinStorageBytesPercentage: jsii.Number(123),
//   						},
//   					},
//   				},
//   			},
//   			DetailedStatusCodesMetrics: &DetailedStatusCodesMetricsProperty{
//   				IsEnabled: jsii.Boolean(false),
//   			},
//   			StorageLensGroupLevel: &StorageLensGroupLevelProperty{
//   				StorageLensGroupSelectionCriteria: &StorageLensGroupSelectionCriteriaProperty{
//   					Exclude: &[]*string{
//   						jsii.String("exclude"),
//   					},
//   					Include: &[]*string{
//   						jsii.String("include"),
//   					},
//   				},
//   			},
//   		},
//   		AwsOrg: &AwsOrgProperty{
//   			Arn: jsii.String("arn"),
//   		},
//   		CostAndUsageReportsPublish: &CostAndUsageReportsPublishProperty{
//   			PrefixLevel: &CostAndUsageReportsPrefixLevelProperty{
//   				IsEnabled: jsii.Boolean(false),
//   				SelectionCriteria: &CostAndUsageReportsSelectionCriteriaProperty{
//   					MaxDepth: jsii.Number(123),
//   					MinDepth: jsii.Number(123),
//   				},
//   			},
//   		},
//   		DataExport: &DataExportProperty{
//   			CloudWatchMetrics: &CloudWatchMetricsProperty{
//   				IsEnabled: jsii.Boolean(false),
//   			},
//   			S3BucketDestination: &S3BucketDestinationProperty{
//   				AccountId: jsii.String("accountId"),
//   				Arn: jsii.String("arn"),
//   				Encryption: &EncryptionProperty{
//   					Ssekms: &SSEKMSProperty{
//   						KeyId: jsii.String("keyId"),
//   					},
//   					Sses3: sses3,
//   				},
//   				Format: jsii.String("format"),
//   				OutputSchemaVersion: jsii.String("outputSchemaVersion"),
//   				Prefix: jsii.String("prefix"),
//   			},
//   			StorageLensTableDestination: &StorageLensTableDestinationProperty{
//   				Encryption: &EncryptionProperty{
//   					Ssekms: &SSEKMSProperty{
//   						KeyId: jsii.String("keyId"),
//   					},
//   					Sses3: sses3,
//   				},
//   				IsEnabled: jsii.Boolean(false),
//   			},
//   		},
//   		Exclude: &BucketsAndRegionsProperty{
//   			Buckets: &[]*string{
//   				jsii.String("buckets"),
//   			},
//   			Regions: &[]*string{
//   				jsii.String("regions"),
//   			},
//   		},
//   		ExpandedPrefixesDataExport: &StorageLensExpandedPrefixesDataExportProperty{
//   			S3BucketDestination: &S3BucketDestinationProperty{
//   				AccountId: jsii.String("accountId"),
//   				Arn: jsii.String("arn"),
//   				Encryption: &EncryptionProperty{
//   					Ssekms: &SSEKMSProperty{
//   						KeyId: jsii.String("keyId"),
//   					},
//   					Sses3: sses3,
//   				},
//   				Format: jsii.String("format"),
//   				OutputSchemaVersion: jsii.String("outputSchemaVersion"),
//   				Prefix: jsii.String("prefix"),
//   			},
//   			StorageLensTableDestination: &StorageLensTableDestinationProperty{
//   				Encryption: &EncryptionProperty{
//   					Ssekms: &SSEKMSProperty{
//   						KeyId: jsii.String("keyId"),
//   					},
//   					Sses3: sses3,
//   				},
//   				IsEnabled: jsii.Boolean(false),
//   			},
//   		},
//   		Id: jsii.String("id"),
//   		Include: &BucketsAndRegionsProperty{
//   			Buckets: &[]*string{
//   				jsii.String("buckets"),
//   			},
//   			Regions: &[]*string{
//   				jsii.String("regions"),
//   			},
//   		},
//   		IntAccessTiers: &IntAccessTiersProperty{
//   			IsEnabled: jsii.Boolean(false),
//   		},
//   		IsEnabled: jsii.Boolean(false),
//   		PrefixDelimiter: jsii.String("prefixDelimiter"),
//   		StorageLensArn: jsii.String("storageLensArn"),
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-s3-storagelens.html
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


// Create a mixin to apply properties to `AWS::S3::StorageLens`.
func NewCfnStorageLensPropsMixin(props *CfnStorageLensMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnStorageLensPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnStorageLensPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnStorageLensPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_s3.CfnStorageLensPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::S3::StorageLens`.
func NewCfnStorageLensPropsMixin_Override(c CfnStorageLensPropsMixin, props *CfnStorageLensMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_s3.CfnStorageLensPropsMixin",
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
		"@aws-cdk/cfn-property-mixins.aws_s3.CfnStorageLensPropsMixin",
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
		"@aws-cdk/cfn-property-mixins.aws_s3.CfnStorageLensPropsMixin",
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

