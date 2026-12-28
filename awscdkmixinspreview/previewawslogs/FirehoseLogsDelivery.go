package previewawslogs

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkmixinspreview/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskinesisfirehose"
	"github.com/aws/constructs-go/constructs/v10"
)

// Delivers vended logs to a Firehose Delivery Stream.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_logs as logs } from '@aws-cdk/mixins-preview';
//   import { aws_kinesisfirehose as interfaces_kinesisfirehose } from 'aws-cdk-lib/interfaces';
//
//   declare const deliveryStreamRef: interfaces_kinesisfirehose.IDeliveryStreamRef;
//   const firehoseLogsDelivery = new logs.FirehoseLogsDelivery(deliveryStreamRef, /* all optional props */ {
//     mandatoryFields: ['mandatoryFields'],
//     outputFormat: 'outputFormat',
//     providedFields: ['providedFields'],
//   });
//
// Experimental.
type FirehoseLogsDelivery interface {
	ILogsDelivery
	// Binds Firehose Delivery Stream to a source resource for the purposes of log delivery and creates a delivery source, a delivery destination, and a connection between them.
	//
	// Note that delivery sources may be reused if one already exists for a source resource/log type pair.
	// Experimental.
	Bind(scope constructs.IConstruct, logType *string, sourceResourceArn *string) ILogsDeliveryConfig
}

// The jsii proxy struct for FirehoseLogsDelivery
type jsiiProxy_FirehoseLogsDelivery struct {
	jsiiProxy_ILogsDelivery
}

// Creates a new Firehose delivery.
// Experimental.
func NewFirehoseLogsDelivery(stream interfacesawskinesisfirehose.IDeliveryStreamRef, props *DeliveryProps) FirehoseLogsDelivery {
	_init_.Initialize()

	if err := validateNewFirehoseLogsDeliveryParameters(stream, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_FirehoseLogsDelivery{}

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_logs.FirehoseLogsDelivery",
		[]interface{}{stream, props},
		&j,
	)

	return &j
}

// Creates a new Firehose delivery.
// Experimental.
func NewFirehoseLogsDelivery_Override(f FirehoseLogsDelivery, stream interfacesawskinesisfirehose.IDeliveryStreamRef, props *DeliveryProps) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/mixins-preview.aws_logs.FirehoseLogsDelivery",
		[]interface{}{stream, props},
		f,
	)
}

func (f *jsiiProxy_FirehoseLogsDelivery) Bind(scope constructs.IConstruct, logType *string, sourceResourceArn *string) ILogsDeliveryConfig {
	if err := f.validateBindParameters(scope, logType, sourceResourceArn); err != nil {
		panic(err)
	}
	var returns ILogsDeliveryConfig

	_jsii_.Invoke(
		f,
		"bind",
		[]interface{}{scope, logType, sourceResourceArn},
		&returns,
	)

	return returns
}

