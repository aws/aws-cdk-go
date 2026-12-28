package awsrekognition


// Amazon Rekognition Video Stream Processor take as input a Kinesis video stream (Input) and a Kinesis data stream (Output).
//
// This is the Amazon Kinesis Data Streams instance to which the Amazon Rekognition stream processor streams the analysis results. This must be created within the constraints specified at [KinesisDataStream](https://docs.aws.amazon.com/rekognition/latest/APIReference/API_KinesisDataStream) .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_rekognition as rekognition } from '@aws-cdk/cfn-property-mixins';
//   const kinesisDataStreamProperty: rekognition.CfnStreamProcessorPropsMixin.KinesisDataStreamProperty = {
//     arn: 'arn',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rekognition-streamprocessor-kinesisdatastream.html
//
type CfnStreamProcessorPropsMixin_KinesisDataStreamProperty struct {
	// ARN of the output Amazon Kinesis Data Streams stream.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-rekognition-streamprocessor-kinesisdatastream.html#cfn-rekognition-streamprocessor-kinesisdatastream-arn
	//
	Arn *string `field:"optional" json:"arn" yaml:"arn"`
}

