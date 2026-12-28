package awsrekognition

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsrekognition/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The `AWS::Rekognition::StreamProcessor` type creates a stream processor used to detect and recognize faces or to detect connected home labels in a streaming video.
//
// Amazon Rekognition Video is a consumer of live video from Amazon Kinesis Video Streams. There are two different settings for stream processors in Amazon Rekognition, one for detecting faces and one for connected home features.
//
// If you are creating a stream processor for detecting faces, you provide a Kinesis video stream (input) and a Kinesis data stream (output). You also specify the face recognition criteria in FaceSearchSettings. For example, the collection containing faces that you want to recognize.
//
// If you are creating a stream processor for detection of connected home labels, you provide a Kinesis video stream for input, and for output an Amazon S3 bucket and an Amazon SNS topic. You can also provide a KMS key ID to encrypt the data sent to your Amazon S3 bucket. You specify what you want to detect in ConnectedHomeSettings, such as people, packages, and pets.
//
// You can also specify where in the frame you want Amazon Rekognition to monitor with BoundingBoxRegionsOfInterest and PolygonRegionsOfInterest. The Name is used to manage the stream processor and it is the identifier for the stream processor. The `AWS::Rekognition::StreamProcessor` resource creates a stream processor in the same Region where you create the Amazon CloudFormation stack.
//
// For more information, see [CreateStreamProcessor](https://docs.aws.amazon.com/rekognition/latest/APIReference/API_CreateStreamProcessor) .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rekognition as rekognition } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   declare const polygonRegionsOfInterest: any;
//   const cfnStreamProcessorPropsMixin = new rekognition.CfnStreamProcessorPropsMixin({
//     boundingBoxRegionsOfInterest: [{
//       height: 123,
//       left: 123,
//       top: 123,
//       width: 123,
//     }],
//     connectedHomeSettings: {
//       labels: ['labels'],
//       minConfidence: 123,
//     },
//     dataSharingPreference: {
//       optIn: false,
//     },
//     faceSearchSettings: {
//       collectionId: 'collectionId',
//       faceMatchThreshold: 123,
//     },
//     kinesisDataStream: {
//       arn: 'arn',
//     },
//     kinesisVideoStream: {
//       arn: 'arn',
//     },
//     kmsKeyId: 'kmsKeyId',
//     name: 'name',
//     notificationChannel: {
//       arn: 'arn',
//     },
//     polygonRegionsOfInterest: polygonRegionsOfInterest,
//     roleArn: 'roleArn',
//     s3Destination: {
//       bucketName: 'bucketName',
//       objectKeyPrefix: 'objectKeyPrefix',
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rekognition-streamprocessor.html
//
type CfnStreamProcessorPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnStreamProcessorMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnStreamProcessorPropsMixin
type jsiiProxy_CfnStreamProcessorPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnStreamProcessorPropsMixin) Props() *CfnStreamProcessorMixinProps {
	var returns *CfnStreamProcessorMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnStreamProcessorPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Rekognition::StreamProcessor`.
func NewCfnStreamProcessorPropsMixin(props *CfnStreamProcessorMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnStreamProcessorPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnStreamProcessorPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnStreamProcessorPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_rekognition.CfnStreamProcessorPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Rekognition::StreamProcessor`.
func NewCfnStreamProcessorPropsMixin_Override(c CfnStreamProcessorPropsMixin, props *CfnStreamProcessorMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_rekognition.CfnStreamProcessorPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnStreamProcessorPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnStreamProcessorPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_rekognition.CfnStreamProcessorPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnStreamProcessorPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_rekognition.CfnStreamProcessorPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnStreamProcessorPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnStreamProcessorPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

